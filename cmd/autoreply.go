package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/wechatctl/internal/config"
	"github.com/wechatctl/internal/db"
	"github.com/wechatctl/internal/openai"
)

var autoreplyCmd = &cobra.Command{
	Use:   "autoreply",
	Short: "Monitor WeChat and auto-reply with AI",
	Long: `Continuously monitor WeChat chats for new messages and generate AI-powered auto-replies.
Requires wechat-cli keys to be configured.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadOrTryWechatCli()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		store := db.NewStoreWithKeys(cfg.DataPath, cfg.Keys, cfg.FallbackKey)
		defer store.Close()

		chatName, _ := cmd.Flags().GetString("chat")
		if chatName == "" {
			fmt.Fprintf(os.Stderr, "Error: --chat flag is required\n")
			os.Exit(1)
		}
		pollInterval, _ := cmd.Flags().GetInt("poll-interval")
		apiKey, _ := cmd.Flags().GetString("api-key")
		model, _ := cmd.Flags().GetString("model")

		if pollInterval <= 0 {
			pollInterval = 5
		}
		if model == "" {
			model = "glm-4-flash"
		}

		client := openai.NewClient(apiKey)

		monitor := NewMessageMonitor(store, chatName, pollInterval, client, model)
		
		// Handle graceful shutdown
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		
		go func() {
			<-sigChan
			fmt.Println("\nStopping auto-reply monitor...")
			monitor.Stop()
			os.Exit(0)
		}()

		if err := monitor.Start(); err != nil {
			log.Fatalf("Monitor error: %v", err)
		}
	},
}

func init() {
	autoreplyCmd.Flags().String("chat", "", "Chat to monitor (username or empty for all)")
	autoreplyCmd.Flags().Int("poll-interval", 5, "Poll interval in seconds")
	autoreplyCmd.Flags().String("api-key", "", "AI API key (or set OPENAI_API_KEY env var)")
	autoreplyCmd.Flags().String("model", "glm-4-flash", "AI model to use")
	rootCmd.AddCommand(autoreplyCmd)
}

// MessageMonitor monitors chat messages and generates auto-replies
type MessageMonitor struct {
	store         *db.Store
	chatName      string
	pollInterval  int
	client       *openai.Client
	model        string
	lastID       map[string]int64
	running      bool
}

func NewMessageMonitor(store *db.Store, chatName string, pollInterval int, client *openai.Client, model string) *MessageMonitor {
	return &MessageMonitor{
		store:        store,
		chatName:     chatName,
		pollInterval: pollInterval,
		client:       client,
		model:        model,
		lastID:       make(map[string]int64),
	}
}

func (m *MessageMonitor) Start() error {
	m.running = true
	fmt.Printf("Starting WeChat auto-reply monitor...\n")
	fmt.Printf("Poll interval: %ds\n", m.pollInterval)
	if m.chatName != "" {
		fmt.Printf("Monitoring chat: %s\n", m.chatName)
	} else {
		fmt.Printf("Monitoring all chats\n")
	}
	fmt.Printf("AI model: %s\n", m.model)
	fmt.Printf("Press Ctrl+C to stop\n\n")

	// Initialize lastID by reading current messages
	if err := m.initLastIDs(); err != nil {
		log.Printf("Warning: could not initialize last message IDs: %v", err)
	}

	ticker := time.NewTicker(time.Duration(m.pollInterval) * time.Second)
	defer ticker.Stop()

	for m.running {
		select {
		case <-ticker.C:
			m.checkForNewMessages()
		}
	}
	return nil
}

func (m *MessageMonitor) Stop() {
	m.running = false
}

func (m *MessageMonitor) initLastIDs() error {
	if m.chatName != "" {
		msgs, err := m.store.ReadMessagesDesc(m.chatName, 1)
		if err == nil && len(msgs) > 0 {
			m.lastID[m.chatName] = msgs[0].MesLocalID
		}
	}
	return nil
}

func (m *MessageMonitor) checkForNewMessages() {
	// Always monitor just the one specified chat
	m.checkChat(m.chatName)
}

func (m *MessageMonitor) checkChat(username string) {
	msgs, err := m.store.ReadMessagesDesc(username, 10)
	if err != nil {
		return
	}

	if len(msgs) == 0 {
		return
	}

	newestID := msgs[0].MesLocalID
	lastID, seen := m.lastID[username]

	if !seen || newestID > lastID {
		// New message detected
		m.lastID[username] = newestID

		if !seen {
			return // First time seeing this chat
		}

		// Process the new message
		for i := len(msgs) - 1; i >= 0; i-- {
			msg := msgs[i]
			if msg.MesLocalID <= lastID {
				break
			}
			// Only process received messages (mes_des != 1)
			if msg.MesDes != 1 {
				m.processMessage(username, &msg)
			}
		}
	}
}

func (m *MessageMonitor) processMessage(username string, msg *db.Message) {
	// Ignore system messages
	if msg.MessageType == 10000 {
		return
	}

	content := msg.MsgContent
	if content == "" {
		return
	}

	fmt.Printf("[%s] New message from %s: %s\n", time.Now().Format("15:04:05"), username, content)

	// Generate AI response
	response, err := m.client.GenerateReply(m.model, username, content)
	if err != nil {
		fmt.Printf("Error generating reply: %v\n", err)
		return
	}

	fmt.Printf("[%s] Auto-reply: %s\n", time.Now().Format("15:04:05"), response)
	// Note: Sending would be done via UI automation here
}

func (m *MessageMonitor) MarshalJSON() ([]byte, error) {
	type alias MessageMonitor
	return json.Marshal(&struct {
		*alias
		Running bool `json:"running"`
	}{
		alias:   (*alias)(m),
		Running: m.running,
	})
}
