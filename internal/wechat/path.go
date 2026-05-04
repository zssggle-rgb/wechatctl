package wechat

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// New path: ~/Library/Containers/com.tencent.xinWeChat/Data/Documents/xwechat_files/<account>/db_storage/
	newWechatBase = "Library/Containers/com.tencent.xinWeChat/Data/Documents/xwechat_files"
	// Old path: ~/Library/Containers/com.tencent.xinWeChat/Data/Library/Application Support/com.tencent.xinWeChat/<ver>/<hash>/
	oldWechatBase = "Library/Containers/com.tencent.xinWeChat/Data/Library/Application Support/com.tencent.xinWeChat"
)

// FindDataPaths finds all WeChat account data directories on this Mac.
func FindDataPaths() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot get home directory: %w", err)
	}

	var paths []string

	// Try new format first: xwechat_files/<account>/db_storage/
	newBase := filepath.Join(home, newWechatBase)
	if entries, err := os.ReadDir(newBase); err == nil {
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			dbStorage := filepath.Join(newBase, e.Name(), "db_storage")
			contactDB := filepath.Join(dbStorage, "contact", "contact.db")
			if _, err := os.Stat(contactDB); err == nil {
				paths = append(paths, dbStorage)
			}
		}
	}

	// Also check old format
	oldBase := filepath.Join(home, oldWechatBase)
	if versions, err := os.ReadDir(oldBase); err == nil {
		for _, ver := range versions {
			if !ver.IsDir() || strings.HasPrefix(ver.Name(), ".") {
				continue
			}
			verPath := filepath.Join(oldBase, ver.Name())
			accounts, err := os.ReadDir(verPath)
			if err != nil {
				continue
			}
			for _, acc := range accounts {
				if !acc.IsDir() || strings.HasPrefix(acc.Name(), ".") {
					continue
				}
				accPath := filepath.Join(verPath, acc.Name())
				contactDB := filepath.Join(accPath, "Contact", "wccontact_new2.db")
				if _, err := os.Stat(contactDB); err == nil {
					paths = append(paths, accPath)
				}
			}
		}
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("no WeChat account data found")
	}

	return paths, nil
}

// IsNewFormat returns true if the path is in the new xwechat_files/db_storage format.
func IsNewFormat(dataPath string) bool {
	return strings.Contains(dataPath, "db_storage")
}
