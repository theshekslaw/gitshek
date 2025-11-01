package keys

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Profile struct {
	Name       string `json:"name"`
	SSHKeyPath string `json:"ssh_key_path"`
	Email      string `json:"email"`
	Host       string `json:"host"` // e.g., "github.com", "gitlab.com"
}

type ProfileConfig struct {
	Profiles      []Profile `json:"profiles"`
	ActiveProfile string    `json:"active_profile"`
}

func getProfileConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gitshek", "profiles.json"), nil
}

func loadProfiles() (*ProfileConfig, error) {
	path, err := getProfileConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &ProfileConfig{Profiles: []Profile{}}, nil
		}
		return nil, err
	}

	var config ProfileConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func saveProfiles(config *ProfileConfig) error {
	path, err := getProfileConfigPath()
	if err != nil {
		return err
	}

	os.MkdirAll(filepath.Dir(path), 0700)

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func AddProfile(name, sshKeyPath, email, host string) error {
	config, err := loadProfiles()
	if err != nil {
		return err
	}

	// Check if profile already exists
	for _, p := range config.Profiles {
		if p.Name == name {
			return fmt.Errorf("profile '%s' already exists", name)
		}
	}

	// Verify SSH key exists
	if _, err := os.Stat(sshKeyPath); os.IsNotExist(err) {
		return fmt.Errorf("SSH key not found at %s", sshKeyPath)
	}

	profile := Profile{
		Name:       name,
		SSHKeyPath: sshKeyPath,
		Email:      email,
		Host:       host,
	}

	config.Profiles = append(config.Profiles, profile)

	return saveProfiles(config)
}

func ListProfiles() ([]Profile, string, error) {
	config, err := loadProfiles()
	if err != nil {
		return nil, "", err
	}
	return config.Profiles, config.ActiveProfile, nil
}

func SwitchProfile(name string) error {
	config, err := loadProfiles()
	if err != nil {
		return err
	}

	// Find the profile
	var profile *Profile
	for i := range config.Profiles {
		if config.Profiles[i].Name == name {
			profile = &config.Profiles[i]
			break
		}
	}

	if profile == nil {
		return fmt.Errorf("profile '%s' not found", name)
	}

	// Update SSH config
	if err := updateSSHConfig(profile); err != nil {
		return err
	}

	// Update git config
	if err := updateGitConfig(profile); err != nil {
		return err
	}

	config.ActiveProfile = name
	return saveProfiles(config)
}

func updateSSHConfig(profile *Profile) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	sshConfigPath := filepath.Join(home, ".ssh", "config")

	// Read existing config
	var existingConfig string
	data, err := os.ReadFile(sshConfigPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	existingConfig = string(data)

	// Remove old gitshek-managed section
	lines := strings.Split(existingConfig, "\n")
	var newLines []string
	skipping := false

	for _, line := range lines {
		if strings.Contains(line, "# gitshek-managed-start") {
			skipping = true
			continue
		}
		if strings.Contains(line, "# gitshek-managed-end") {
			skipping = false
			continue
		}
		if !skipping {
			newLines = append(newLines, line)
		}
	}

	// Add new gitshek-managed section
	newConfig := strings.Join(newLines, "\n")
	newConfig = strings.TrimSpace(newConfig)

	if newConfig != "" {
		newConfig += "\n\n"
	}

	newConfig += fmt.Sprintf(`# gitshek-managed-start
Host %s
  HostName %s
  User git
  IdentityFile %s
  IdentitiesOnly yes
# gitshek-managed-end
`, profile.Host, profile.Host, profile.SSHKeyPath)

	return os.WriteFile(sshConfigPath, []byte(newConfig), 0600)
}

func updateGitConfig(profile *Profile) error {
	// User will update git config manually
	_ = profile // Mark as used
	return nil
}
