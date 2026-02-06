package main

import (
	"context"
	"log"
	"time"

	"github.com/go-rod/rod"
	"github.com/ibreez3/xhs-go/xhs"
)

func main() {
	// Initialize browser
	browser := rod.New().MustConnect()
	defer browser.MustClose()

	// Create client
	client := xhs.New(browser)

	// Check login status
	log.Println("Checking login status...")
	isLoggedIn, err := client.CheckLoginStatus(context.Background())
	if err != nil {
		log.Fatal("Failed to check login status:", err)
	}

	if !isLoggedIn {
		log.Println("Not logged in, getting QR code for login...")
		qrCode, alreadyLoggedIn, err := client.GetLoginQrcode(context.Background())
		if err != nil {
			log.Fatal("Failed to get QR code:", err)
		}

		if !alreadyLoggedIn {
			log.Println("QR code received. Please scan to login.")
			log.Println("QR Code Data:", qrCode)

			// Wait for login completion
			loggedIn := false
			for i := 0; i < 60; i++ { // Wait up to 3 minutes
				if client.WaitForLogin(context.Background()) {
					loggedIn = true
					log.Println("Login successful!")
					break
				}
				time.Sleep(3 * time.Second)
			}

			if !loggedIn {
				log.Fatal("Login timeout")
			}
		}
	} else {
		log.Println("Already logged in")
	}

	// Example: Get feeds list
	log.Println("Getting feeds list...")
	feeds, err := client.GetFeedsList(context.Background())
	if err != nil {
		log.Printf("Failed to get feeds list: %v", err)
	} else {
		log.Printf("Retrieved %d feeds", len(feeds))
		if len(feeds) > 0 {
			log.Printf("First feed title: %s", feeds[0].Title)
		}
	}

	// Example: Search feeds
	log.Println("Searching feeds for 'technology'...")
	searchResults, err := client.SearchFeeds(context.Background(), "technology")
	if err != nil {
		log.Printf("Failed to search feeds: %v", err)
	} else {
		log.Printf("Found %d feeds for 'technology'", len(searchResults))
	}

	// Example: Get current user profile
	log.Println("Getting my profile...")
	myProfile, err := client.GetMyProfile(context.Background())
	if err != nil {
		log.Printf("Failed to get my profile: %v", err)
	} else {
		log.Printf("My nickname: %s", myProfile.UserBasicInfo.Nickname)
		log.Printf("Followers count: %d", myProfile.UserBasicInfo.Followers)
	}
}