package main

import (
	"errors"
	"fmt"
	"log"
	"time"
)

// -------------------------------
// Main SMS Functions
// -------------------------------

// Retries sendSMS up to 3 times
func sendSMSWithRetry(message string, retries int) (int, error) {
	var err error
	var cost int

	for attempt := 1; attempt <= retries; attempt++ {
		cost, err = sendSMS(message)
		if err == nil {
			log.Printf("[SUCCESS] SMS sent: '%s' | Cost: %d | Attempt: %d\n", message, cost, attempt)
			return cost, nil
		}

		log.Printf("[ERROR] SMS failed: '%s' | Attempt: %d | Error: %v\n", message, attempt, err)
		time.Sleep(200 * time.Millisecond) // backoff
	}

	return 0, errors.New("failed to send SMS after retries: " + err.Error())
}

// Sends SMS to customer + spouse
func sendSMSToCouple(msgToCustomer, msgToSpouse string) (int, error) {

	log.Println("Sending SMS to customer...")
	cost1, err := sendSMSWithRetry(msgToCustomer, 3)
	if err != nil {
		return 0, err
	}

	log.Println("Sending SMS to spouse...")
	cost2, err := sendSMSWithRetry(msgToSpouse, 3)
	if err != nil {
		return 0, err
	}

	total := cost1 + cost2
	log.Printf("Total cost for couple: %d\n", total)

	return total, nil
}

// -------------------------------
// Bulk Sender
// -------------------------------

type Couple struct {
	CustomerMsg string
	SpouseMsg   string
}

func sendBulkCoupleSMS(couples []Couple) ([]int, error) {
	var results []int

	for i, c := range couples {
		log.Printf("Processing couple #%d\n", i+1)
		total, err := sendSMSToCouple(c.CustomerMsg, c.SpouseMsg)
		if err != nil {
			log.Printf("[FAILED] Couple #%d | Error: %v\n", i+1, err)
			results = append(results, 0)
			continue
		}
		results = append(results, total)
	}

	return results, nil
}

// -------------------------------
// Provided function (don’t touch)
// -------------------------------

func sendSMS(message string) (int, error) {
	const maxTextLen = 25
	const costPerChar = 2
	if len(message) > maxTextLen {
		return 0, fmt.Errorf("can't send texts over %v characters", maxTextLen)
	}
	return costPerChar * len(message), nil
}

// -------------------------------
// Test Helpers
// -------------------------------

func testSendSMSToCouple() {
	fmt.Println("\n=== TEST: sendSMSToCouple ===")
	total, err := sendSMSToCouple("I love you", "See you soon")
	fmt.Println("Result:", total, err)
}

func testSendBulk() {
	fmt.Println("\n=== TEST: sendBulkCoupleSMS ===")

	couples := []Couple{
		{"Hi babe", "Love you"},
		{"Let's watch a movie", "Sure!"},
		{"This message is way too long and should fail because it exceeds 25 characters", "Hi"},
	}

	results, _ := sendBulkCoupleSMS(couples)
	fmt.Println("Bulk results:", results)
}

// -------------------------------
// Main
// -------------------------------

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	testSendSMSToCouple()
	testSendBulk()
}

// === TEST: sendSMSToCouple ===
// 2025/12/10 11:26:40 error2.go:36: Sending SMS to customer...
// 2025/12/10 11:26:40 error2.go:22: [SUCCESS] SMS sent: 'I love you' | Cost: 20 | Attempt: 1
// 2025/12/10 11:26:40 error2.go:42: Sending SMS to spouse...
// 2025/12/10 11:26:40 error2.go:22: [SUCCESS] SMS sent: 'See you soon' | Cost: 24 | Attempt: 1
// 2025/12/10 11:26:40 error2.go:49: Total cost for couple: 44
// Result: 44 <nil>

// === TEST: sendBulkCoupleSMS ===
// 2025/12/10 11:26:40 error2.go:67: Processing couple #1
// 2025/12/10 11:26:40 error2.go:36: Sending SMS to customer...
// 2025/12/10 11:26:40 error2.go:22: [SUCCESS] SMS sent: 'Hi babe' | Cost: 14 | Attempt: 1
// 2025/12/10 11:26:40 error2.go:42: Sending SMS to spouse...
// 2025/12/10 11:26:40 error2.go:22: [SUCCESS] SMS sent: 'Love you' | Cost: 16 | Attempt: 1
// 2025/12/10 11:26:40 error2.go:49: Total cost for couple: 30
// 2025/12/10 11:26:40 error2.go:67: Processing couple #2
// 2025/12/10 11:26:40 error2.go:36: Sending SMS to customer...
// 2025/12/10 11:26:40 error2.go:22: [SUCCESS] SMS sent: 'Let's watch a movie' | Cost: 38 | Attempt: 1
// 2025/12/10 11:26:40 error2.go:42: Sending SMS to spouse...
// 2025/12/10 11:26:40 error2.go:22: [SUCCESS] SMS sent: 'Sure!' | Cost: 10 | Attempt: 1
// 2025/12/10 11:26:40 error2.go:49: Total cost for couple: 48
// 2025/12/10 11:26:40 error2.go:67: Processing couple #3
// 2025/12/10 11:26:40 error2.go:36: Sending SMS to customer...
// 2025/12/10 11:26:40 error2.go:26: [ERROR] SMS failed: 'This message is way too long and should fail because it exceeds 25 characters' | Attempt: 1 | Error: can't send texts over 25 characters
// 2025/12/10 11:26:40 error2.go:26: [ERROR] SMS failed: 'This message is way too long and should fail because it exceeds 25 characters' | Attempt: 2 | Error: can't send texts over 25 characters
// 2025/12/10 11:26:40 error2.go:26: [ERROR] SMS failed: 'This message is way too long and should fail because it exceeds 25 characters' | Attempt: 3 | Error: can't send texts over 25 characters
// 2025/12/10 11:26:40 error2.go:70: [FAILED] Couple #3 | Error: failed to send SMS after retries: can't send texts over 25 characters
// Bulk results: [30 48 0]