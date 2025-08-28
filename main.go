package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/smtp"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

// OTPData represents the structure for OTP information from embeds
type OTPData struct {
	From string `json:"from"`
	To   string `json:"to"`
	OTP  string `json:"otp"`
}

var (
	token string
	gmailEmail string
	gmailAppPassword string
)

func init() {
    // Try to load .env file
    if err := godotenv.Load(); err != nil {
        log.Println("Warning: could not load .env file, relying on system environment variables")
    }

    // Read environment variables
    token = os.Getenv("DISCORD_BOT_TOKEN")
    gmailEmail = os.Getenv("GOOGLE_USER_EMAIL")
    gmailAppPassword = os.Getenv("GOOGLE_APP_PASSWORD")

    // Check what’s missing and log warnings
    if token == "" {
        log.Println("Warning: DISCORD_BOT_TOKEN is not set. Discord bot features may not work.")
    }
    if gmailEmail == "" {
        log.Println("Warning: GOOGLE_USER_EMAIL is not set. Email sending may not work.")
    }
    if gmailAppPassword == "" {
        log.Println("Warning: GOOGLE_APP_PASSWORD is not set. Email sending may not work.")
    }
}

func main() {
    if token == "" {
        log.Println("No DISCORD_BOT_TOKEN provided. Discord bot will not start.")
        return
    }

    // Create a new Discord session
    dg, err := discordgo.New("Bot " + token)
    if err != nil {
        log.Println("Error creating Discord session:", err)
        return
    }

    // Register the messageCreate callback
    dg.AddHandler(messageCreate)

    // Set intents
    dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

    // Try to open a connection
    if err := dg.Open(); err != nil {
        log.Println("Error opening Discord connection:", err)
        return
    }
    defer dg.Close()

    fmt.Println("Bot is now running. Press CTRL-C to exit.")
	fmt.Println("Listening for OTP messages...")

    // Wait for termination signal
    sc := make(chan os.Signal, 1)
    signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
    <-sc

    fmt.Println("Shutting down gracefully...")
}


func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Check if message has embeds and process them
	if len(m.Embeds) > 0 {
		for _, embed := range m.Embeds {
			otpData := extractOTPFromEmbed(embed)
			if otpData != nil {
				log.Printf("OTP Data detected: %+v", otpData)
				
				// Send email with OTP data
				err := sendOTPEmail(otpData)
				if err != nil {
					log.Printf("Error sending OTP email: %v", err)
				} else {
					log.Printf("OTP email sent successfully to: %s", otpData.To)
				}
			}
		}
	}

	// Ignore all messages created by a bot
	if m.Author.Bot {
		return
	}

	// Handle !ping command
	if strings.ToLower(m.Content) == "!ping" {
		_, err := s.ChannelMessageSend(m.ChannelID, "Pong! 🏓")
		if err != nil {
			log.Printf("Error sending ping response: %v", err)
		}
		return
	}

	// Handle !embed command
	if strings.ToLower(m.Content) == "!embed" {
		embed := createOTPEmbed()
		_, err := s.ChannelMessageSendEmbed(m.ChannelID, embed)
		if err != nil {
			log.Printf("Error sending embed: %v", err)
		}
		return
	}
}

func createOTPEmbed() *discordgo.MessageEmbed {
	// Generate random 6-digit OTP
	otp := fmt.Sprintf("%06d", rand.Intn(1000000))
	
	// Generate fake emails
	domains := []string{"example.com", "test.org", "demo.net", "sample.io"}
	users := []string{"user", "admin", "test", "demo", "customer", "support"}
	
	fromEmail := fmt.Sprintf("%s%d@%s", 
		users[rand.Intn(len(users))], 
		rand.Intn(100), 
		domains[rand.Intn(len(domains))])
	
	toEmail := fmt.Sprintf("%s%d@%s", 
		users[rand.Intn(len(users))], 
		rand.Intn(100), 
		domains[rand.Intn(len(domains))])

	// Create embed with fields
	embed := &discordgo.MessageEmbed{
		Title:       "OTP Code Example",
		Color:       0xe7979b, // Green color
		Timestamp:   time.Now().Format(time.RFC3339),
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:   "To",
				Value:  toEmail,
				Inline: true,
			},
			{
				Name:   "From",
				Value:  fromEmail,
				Inline: true,
			},
			{
				Name:   "OTP",
				Value:  fmt.Sprintf("`%s`", otp),
				Inline: true,
			},
		},
	}

	return embed
}

// extractOTPFromEmbed checks if an embed has From, To, and OTP fields and extracts them
func extractOTPFromEmbed(embed *discordgo.MessageEmbed) *OTPData {
	if embed.Fields == nil || len(embed.Fields) == 0 {
		return nil
	}

	otpData := &OTPData{}
	foundFields := 0

	for _, field := range embed.Fields {
		fieldName := strings.ToLower(strings.TrimSpace(field.Name))
		
		switch fieldName {
		case "from":
			otpData.From = strings.TrimSpace(field.Value)
			foundFields++
		case "to":
			otpData.To = strings.TrimSpace(field.Value)
			foundFields++
		case "otp":
			// Remove markdown formatting if present (like backticks)
			otp := strings.TrimSpace(field.Value)
			otp = strings.Trim(otp, "`")
			otpData.OTP = otp
			foundFields++
		}
	}

	// Return OTP data only if all three fields are found
	if foundFields == 3 {
		return otpData
	}

	return nil
}

// sendOTPEmail sends an email using Gmail SMTP with OTP data
func sendOTPEmail(otpData *OTPData) error {
	// Gmail SMTP configuration
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"
	
	// Email content
	subject := otpData.OTP
	body := fmt.Sprintf("To: %s\nFrom: %s\n\nOTP: %s\nDate: %s", 
		otpData.To,
		otpData.From,
		otpData.OTP, 
		time.Now().Format("2006-01-02 15:04:05 MST"))
	
	// Construct email message with custom headers
	message := fmt.Sprintf(`From: %s
To: %s
Subject: %s
X-OTP: %s
X-Date-Generated: %s
Original-From: %s
Original-To: %s
MIME-Version: 1.0
Content-Type: text/plain; charset=utf-8

%s`, 
		gmailEmail,
		gmailEmail,
		subject,
		otpData.OTP,
		time.Now().Format(time.RFC3339),
		otpData.From,
		otpData.To,
		body)

	// Authentication
	auth := smtp.PlainAuth("", gmailEmail, gmailAppPassword, smtpHost)
	
	// Send email
	err := smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		gmailEmail,
		[]string{gmailEmail},
		[]byte(message),
	)
	
	return err
}