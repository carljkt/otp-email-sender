# OTP Email Sender

This is a Go program that sends an OTP (One-Time Password) email using Gmail's SMTP server. The program is designed to be built as a Windows executable (`OTPSender.exe`).

## Features

- Sends OTP emails via Gmail's SMTP server.
- Supports plain-text email content with custom headers (`X-OTP`, `Original-From`, `Original-To`).
- Builds a Windows executable using `go-winres` and a batch script.
- Configurable sender email addresses.

## Prerequisites

- **Go**: Version 1.24 or later.
- **Gmail Account**: A Gmail account with an [App Password](https://myaccount.google.com/security) for SMTP authentication.
- **go-winres**: For embedding an icon in the Windows executable

## Installation

1. **Clone the Repository** (or create a project directory):

   ```bash
   git clone https://github.com/carljkt/otp-email-sender
   cd otp-email-sender
   ```

2. **Install Dependencies**:

   - Ensure Go is installed and configured (`go version` to verify).
   - Install the `go-winres` tool for icon embedding:

     ```bash
     go install github.com/tc-hib/go-winres@latest
     ```

## Configuration

1. Create a `.env` file in the root directory if running directly or beside the exeutable:

```env
DISCORD_BOT_TOKEN=your_discord_bot_token

GOOGLE_USER_EMAIL=your_gmail_account_email
GOOGLE_APP_PASSWORD=your_app_password_without_spaces
```

## Usage

### Running the Program Directly

1. Run the program:

   ```bash
   go run main.go
   ```

2. Check your email inbox (and Spam/Junk folder) for the OTP email.

### Building the Windows Executable

1. Generate the .syso file from winres.json

   ```bash
   go-winres make
   ```

2. Run the provided batch script to build the executable:

   ```bash
   build.bat
   ```

3. A `dist` directory will be created and inside is the executable file.
4. Before running the executable, make sure a `.env` file is present in the same directory as the built executable:

   ```
   dist/
   ├─ OTPSender.exe   <-- your compiled executable
   ├─ .env            <-- required environment file
   ```

5. Run the executable:

   ```bash
   OTPSender.exe
   ```

## Example Email

**Subject**: `123456`

**Headers**:

```
From: your-email@gmail.com
To: your-email@gmail.com
Subject: 123456
X-OTP: 123456
X-Date-Generated: 2025-08-27T22:06:00Z
Original-From: support@example.com
Original-To: user@example.com
MIME-Version: 1.0
Content-Type: text/plain; charset=utf-8
```

**Body**:

```
To: user@example.com
From: support@example.com

OTP: 123456
Date: 2025-08-27 22:06:00 PST
```

## Troubleshooting

- **Email Not Received**:

  - Verify Gmail App Password is correct.
  - Check Spam/Junk folder.

- **Build Fails**:
  - Check that `go-winres` is installed and `rsrc_windows_xxx.syso` is valid.
  - Ensure `GOOS=windows` and `GOARCH=amd64` are set correctly.
