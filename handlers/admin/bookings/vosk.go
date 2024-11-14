package bookingsHandler

// import (
// 	"encoding/json"
// 	"fmt"
// 	"os"
// 	"path"
// 	bookings "security_provider_backend/dto/admin/bookings"

// 	vosk "github.com/alphacep/vosk-api/go"

// 	"github.com/gofiber/fiber/v2"
// )

// func VoskImplementation(c *fiber.Ctx) error {

// 	wd, err := os.Getwd()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": fmt.Sprintf("Error getting current directory: %v", err),
// 		})
// 	}

// 	modelPath := path.Join(wd, "models")

// 	// modelPath := "models/vosk-model-en-us-0.22"

// 	voskModel, err := vosk.NewModel(modelPath)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": fmt.Sprintf("Failed to load Vosk model: %v", err),
// 		})
// 	}
// 	defer voskModel.Free()

// 	file, err := c.FormFile("audio_file")
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Audio file not provided",
// 		})
// 	}

// 	tempFile, err := os.CreateTemp("", "audio-*.wav")
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Unable to save audio file",
// 		})
// 	}
// 	defer os.Remove(tempFile.Name())

// 	if err := c.SaveFile(file, tempFile.Name()); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to save audio file",
// 		})
// 	}

// 	sampleRate := 16000.0
// 	recognizer, err := vosk.NewRecognizer(voskModel, sampleRate)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to initialize recognizer",
// 		})
// 	}
// 	defer recognizer.Free()

// 	audioData, err := os.ReadFile(tempFile.Name())
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to read audio file",
// 		})
// 	}

// 	if recognizer.AcceptWaveform(audioData) == 0 {
// 		partialResult := recognizer.PartialResult()
// 		fmt.Println("Partial result:", partialResult)
// 	}

// 	finalResult := recognizer.FinalResult()

// 	var result map[string]interface{}
// 	if err := json.Unmarshal([]byte(finalResult), &result); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to parse transcription result",
// 		})
// 	}

// 	transcribedText, ok := result["text"].(string)
// 	if !ok {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to extract text from transcription result",
// 		})
// 	}

// 	finalResponse := bookings.GetVoskBookingsPaginationRes{
// 		Status:  true,
// 		Message: "Successfully transcribed audio",
// 		Data:    transcribedText,
// 	}

// 	return c.Status(fiber.StatusOK).JSON(finalResponse)
// }
