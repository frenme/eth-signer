package crypto

import (
	"strings"
	"testing"
)

func TestGeneratePrivateKey(t *testing.T) {
	key, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal("Failed to generate private key:", err)
	}
	
	if key == nil {
		t.Fatal("Generated key is nil")
	}
}

func TestPrivateKeyFromHex(t *testing.T) {
	testKey := "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	
	key, err := PrivateKeyFromHex(testKey)
	if err != nil {
		t.Fatal("Failed to parse private key:", err)
	}
	
	if key == nil {
		t.Fatal("Parsed key is nil")
	}
	
	keyHex := PrivateKeyToHex(key)
	if keyHex != testKey {
		t.Fatalf("Round trip failed: expected %s, got %s", testKey, keyHex)
	}
}

func TestPrivateKeyFromHexWithPrefix(t *testing.T) {
	testKey := "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	expectedKey := "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	
	key, err := PrivateKeyFromHex(testKey)
	if err != nil {
		t.Fatal("Failed to parse private key with prefix:", err)
	}
	
	keyHex := PrivateKeyToHex(key)
	if keyHex != expectedKey {
		t.Fatalf("Failed to handle 0x prefix: expected %s, got %s", expectedKey, keyHex)
	}
}

func TestPrivateKeyValidation(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{"empty key", "", true},
		{"too short", "123", true},
		{"too long", "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff8012", true},
		{"invalid hex", "zz0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80", true},
		{"valid key", "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80", false},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := PrivateKeyFromHex(tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("PrivateKeyFromHex() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetPublicKeyAddress(t *testing.T) {
	testKey := "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	expectedAddress := "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"
	
	key, err := PrivateKeyFromHex(testKey)
	if err != nil {
		t.Fatal("Failed to parse private key:", err)
	}
	
	address := GetPublicKeyAddress(key)
	if !strings.EqualFold(address, expectedAddress) {
		t.Fatalf("Wrong address: expected %s, got %s", expectedAddress, address)
	}
}