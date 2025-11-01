package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
)

type KeyPair struct {
	PrivateKeyPath string
	PublicKeyPath  string
	PublicKey      string
}

func GenerateSSHKey(name string) (*KeyPair, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		return nil, err
	}

	privateKeyPath := filepath.Join(sshDir, name)
	publicKeyPath := filepath.Join(sshDir, name+".pub")

	// Generate ED25519 key pair
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	// Encode private key
	privBytes, err := ssh.MarshalPrivateKey(privKey, "")
	if err != nil {
		return nil, err
	}

	privPEM := pem.EncodeToMemory(privBytes)
	if err := os.WriteFile(privateKeyPath, privPEM, 0600); err != nil {
		return nil, err
	}

	// Encode public key
	sshPubKey, err := ssh.NewPublicKey(pubKey)
	if err != nil {
		return nil, err
	}

	pubKeyStr := string(ssh.MarshalAuthorizedKey(sshPubKey))
	if err := os.WriteFile(publicKeyPath, []byte(pubKeyStr), 0644); err != nil {
		return nil, err
	}

	fmt.Printf("✅ SSH key pair generated:\n")
	fmt.Printf("   Private: %s\n", privateKeyPath)
	fmt.Printf("   Public:  %s\n", publicKeyPath)

	return &KeyPair{
		PrivateKeyPath: privateKeyPath,
		PublicKeyPath:  publicKeyPath,
		PublicKey:      pubKeyStr,
	}, nil
}