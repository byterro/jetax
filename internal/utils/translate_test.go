package utils_test

import (
	"context"
	"jetax/internal/utils"
	"testing"
	"time"
)

func TestTranslateService_Translate(t *testing.T) {
	// Skip if no Ollama service available
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testCases := []struct {
		name     string
		text     string
		wantErr  bool
		skipTest bool
	}{
		{
			name:    "Empty text",
			text:    "",
			wantErr: true,
		},
		{
			name:    "Simple Japanese text",
			text:    "こんにちは",
			wantErr: false,
		},
		{
			name:    "Complex Japanese sentence",
			text:    "【ダメな事ほど気持ちイイ】【生徒と担任の背徳SEX】ダメだダメだと思う程淫らに交わる背徳快感！学校で一番、銀河系で一番可愛い澪に告白された担任の僕。僕には妻がいるのに…教師として止めなければならないのに…澪に好き好きと求められ誘惑に負けた。「先生…何で中に出してくれないの？」「先生…もう一回シテ」僕のチンポで痙攣ビクビク何度もイキまくるエロ過ぎる澪があまりにも気持ち良過ぎた…ごめんなさい…。",
			wantErr: false,
		},
	}

	// Create translate service
	service, err := utils.NewTranslateService("http://localhost:11434", "sakura-14b-v3.5:latest")
	if err != nil {
		t.Skipf("Failed to create translate service: %v", err)
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			result, err := service.Translate(ctx, tc.text)

			if tc.wantErr {
				if err == nil {
					t.Errorf("Translate(%q) expected error, got nil", tc.text)
				}
				return
			}

			if err != nil {
				t.Skipf("Translate(%q) failed: %v (Ollama service may not be available)", tc.text, err)
				return
			}

			if result == "" {
				t.Errorf("Translate(%q) returned empty result", tc.text)
			}

			t.Logf("Translate(%q) = %q", tc.text, result)
		})
	}
}

func TestNewTranslateService(t *testing.T) {
	testCases := []struct {
		name      string
		host      string
		modelName string
		wantErr   bool
	}{
		{
			name:      "Valid parameters",
			host:      "http://localhost:11434",
			modelName: "qwen2.5:3b",
			wantErr:   false,
		},
		{
			name:      "Empty host (use default)",
			host:      "",
			modelName: "qwen2.5:3b",
			wantErr:   false,
		},
		{
			name:      "Invalid host URL",
			host:      "invalid-url",
			modelName: "qwen2.5:3b",
			wantErr:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service, err := utils.NewTranslateService(tc.host, tc.modelName)

			if tc.wantErr {
				if err == nil {
					t.Errorf("NewTranslateService(%q, %q) expected error, got nil", tc.host, tc.modelName)
				}
				return
			}

			if err != nil {
				t.Errorf("NewTranslateService(%q, %q) unexpected error: %v", tc.host, tc.modelName, err)
				return
			}

			if service == nil {
				t.Errorf("NewTranslateService(%q, %q) returned nil service", tc.host, tc.modelName)
			}
		})
	}
}
