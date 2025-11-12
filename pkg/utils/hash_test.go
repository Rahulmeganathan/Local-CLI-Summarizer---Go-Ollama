package utils

import "testing"

func TestGenerateHash(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		model    string
		wantSame bool
	}{
		{
			name:     "same input produces same hash",
			content:  "test content",
			model:    "llama2",
			wantSame: true,
		},
		{
			name:     "different content produces different hash",
			content:  "different content",
			model:    "llama2",
			wantSame: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash1 := GenerateHash(tt.content, tt.model)
			hash2 := GenerateHash("test content", "llama2")

			if tt.wantSame && hash1 != hash2 {
				t.Errorf("Expected same hash, got different: %s vs %s", hash1, hash2)
			}
			if !tt.wantSame && hash1 == hash2 {
				t.Errorf("Expected different hash, got same: %s", hash1)
			}

			// SHA256 hash should always be 64 chars (32 bytes in hex)
			if len(hash1) != 64 {
				t.Errorf("Expected hash length 64, got %d", len(hash1))
			}
		})
	}
}

func TestGenerateShortHash(t *testing.T) {
	content := "test content"
	model := "llama2"

	shortHash := GenerateShortHash(content, model)

	if len(shortHash) != 16 {
		t.Errorf("Expected short hash length 16, got %d", len(shortHash))
	}

	fullHash := GenerateHash(content, model)
	if shortHash != fullHash[:16] {
		t.Errorf("Short hash should be first 16 chars of full hash")
	}
}

func TestHashDeterminism(t *testing.T) {
	content := "test content"
	model := "llama2"

	// Generate hash multiple times
	hash1 := GenerateHash(content, model)
	hash2 := GenerateHash(content, model)
	hash3 := GenerateHash(content, model)

	if hash1 != hash2 || hash2 != hash3 {
		t.Errorf("Hash should be deterministic, got different values")
	}
}

func TestHashModelSeparation(t *testing.T) {
	content := "test content"

	hash1 := GenerateHash(content, "llama2")
	hash2 := GenerateHash(content, "mistral")

	if hash1 == hash2 {
		t.Errorf("Different models should produce different hashes")
	}
}
