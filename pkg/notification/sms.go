package notification

import (
	"fmt"
	"log"
	"os"
)

func SendSMS(phone, message string) error {
	provider := os.Getenv("SMS_PROVIDER")
	switch provider {
	case "mock":
		log.Printf("[SMS MOCK] To: %s | Message: %s", phone, message)
		return nil
	default:
		return fmt.Errorf("unsupported SMS provider: %s", provider)
	}
}
