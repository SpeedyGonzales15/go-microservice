package utils

import (
	"log"
	"time"
)

func InitLogger() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func LogUserAction(action string, userID int, userName string) {

	log.Printf("[ASYNC LOG] Action: %s, UserID: %d, UserName: %s, Time: %s",
		action, userID, userName, time.Now().Format(time.RFC3339))

	time.Sleep(10 * time.Millisecond)
}

func SendNotification(title, email string) {

	log.Printf("[ASYNC NOTIFICATION] Title: %s, Email: %s, Time: %s",
		title, email, time.Now().Format(time.RFC3339))

	time.Sleep(20 * time.Millisecond)
}
