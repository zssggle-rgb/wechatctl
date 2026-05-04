package automation

// WeComAutomator handles WeCom (企业微信) client automation
type WeComAutomator struct {
	*WeChatAutomator
	bundleID string
}

// NewWeComAutomator creates a new WeCom automation instance
func NewWeComAutomator() *WeComAutomator {
	return &WeComAutomator{
		WeChatAutomator: NewWeChatAutomator(),
		bundleID:        weComBundleID,
	}
}
