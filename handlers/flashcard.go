package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"

	"backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
	"gorm.io/gorm"
)

type FlashcardHandler struct{ DB *gorm.DB }

type AIResponse struct {
	CorrectedWord string `json:"corrected_word"`
	IPA           string `json:"ipa"`
	Details       []struct {
		Definition string   `json:"definition"`
		Example    string   `json:"example"`
		Synonyms   []string `json:"synonyms"`
	} `json:"details"`
}

func (h *FlashcardHandler) CreateFlashcard(c *gin.Context) {
	var input struct {
		SetID uint   `json:"set_id"`
		Word  string `json:"word"`
	}

	// 1. Kiểm tra đầu vào
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu JSON không hợp lệ"})
		return
	}
	log.Printf("==> Đang tạo card cho từ: %s (SetID: %d)", input.Word, input.SetID)

	// 2. Kiểm tra API Key
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Println("ERROR: Thiếu GEMINI_API_KEY trong file .env")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server thiếu API Key"})
		return
	}

	// 3. Gọi AI xử lý
	aiRes, err := h.processWithAI(input.Word, apiKey)
	if err != nil {
		log.Printf("ERROR AI: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 4. Lưu vào Database
	dataJSON, _ := json.Marshal(aiRes.Details)
	card := models.Flashcard{
		SetID: input.SetID,
		Word:  aiRes.CorrectedWord,
		IPA:   aiRes.IPA,
		Data:  string(dataJSON),
	}

	if err := h.DB.Create(&card).Error; err != nil {
		log.Printf("ERROR DB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi khi lưu vào Database"})
		return
	}

	log.Printf("==> Thêm thẻ thành công: %s", aiRes.CorrectedWord)
	c.JSON(http.StatusOK, card)
}

func (h *FlashcardHandler) processWithAI(word string, apiKey string) (*AIResponse, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("không thể tạo client AI: %v", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")

	// Cấu hình AI để trả về kết quả ổn định hơn
	model.SetTemperature(0.2)

	prompt := fmt.Sprintf(`
		Task: Analyze the English word: "%s".
		Return ONLY a valid JSON object. No extra text, no markdown.
		Structure:
		{
		  "corrected_word": "word",
		  "ipa": "/.../",
		  "details": [
		    {
		      "definition": "Nghĩa tiếng Việt",
		      "example": "English example",
		      "synonyms": ["syn1", "syn2"]
		    }
		  ]
		}
	`, word)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("AI không phản hồi: %v", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("AI trả về kết quả rỗng")
	}

	// Lấy chuỗi raw từ AI
	var rawStr string
	for _, part := range resp.Candidates[0].Content.Parts {
		rawStr += fmt.Sprintf("%v", part)
	}

	// Debug: In ra kết quả AI trả về trong Terminal
	log.Printf("--- AI RAW OUTPUT ---\n%s\n--------------------", rawStr)

	// Dùng Regex lấy đúng phần JSON nằm giữa cặp ngoặc nhọn {}
	re := regexp.MustCompile(`(?s)\{.*\}`)
	jsonMatch := re.FindString(rawStr)
	if jsonMatch == "" {
		return nil, fmt.Errorf("AI không trả về đúng định dạng JSON")
	}

	var result AIResponse
	if err := json.Unmarshal([]byte(jsonMatch), &result); err != nil {
		return nil, fmt.Errorf("lỗi phân giải JSON: %v", err)
	}

	return &result, nil
}
