package main

import "testing"

func TestValidSHA256Digest(t *testing.T) {
	valid := "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if !validSHA256Digest(valid) {
		t.Fatal("digest SHA-256 válido foi rejeitado")
	}
	for _, digest := range []string{"", "0123456789abcdef", "sha256:xyz", "sha256:0123456789abcdef"} {
		if validSHA256Digest(digest) {
			t.Fatalf("digest inválido aceito: %q", digest)
		}
	}
}

func TestValidReleaseAssetURL(t *testing.T) {
	for _, raw := range []string{
		"https://github.com/beemoon23/SnowToolkit/releases/download/latest/SnowToolkit.exe",
	} {
		if !validReleaseAssetURL(raw) {
			t.Fatalf("URL oficial rejeitada: %s", raw)
		}
	}
	for _, raw := range []string{
		"http://github.com/beemoon23/SnowToolkit.exe",
		"https://github.com.attacker.example/SnowToolkit.exe",
		"https://attacker.example/SnowToolkit.exe",
		"https://user:pass@github.com/SnowToolkit.exe",
	} {
		if validReleaseAssetURL(raw) {
			t.Fatalf("URL não confiável aceita: %s", raw)
		}
	}
}
