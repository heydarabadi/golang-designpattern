package main

import "fmt"

//////////////////////////////////////////////////////////////
// Sender Interface (Implementation Side of the Bridge)
//////////////////////////////////////////////////////////////

// Sender defines the behavior for sending a message.
// Any delivery mechanism (Email, SMS, Telegram, etc.)
// must implement this interface.
type Sender interface {
	Send(message string)
}

//////////////////////////////////////////////////////////////
// Concrete Senders
//////////////////////////////////////////////////////////////

// EmailSender represents sending messages via email.
type EmailSender struct{}

// Send sends the message using email.
func (e *EmailSender) Send(message string) {
	fmt.Println("Email sent" + "--" + message)
}

// SmsSender represents sending messages via SMS.
type SmsSender struct{}

// Send sends the message using SMS.
func (s *SmsSender) Send(message string) {
	fmt.Println("SMS sent" + "--" + message)
}

// TelegramSender represents sending messages via Telegram.
type TelegramSender struct{}

// Send sends the message using Telegram.
func (t *TelegramSender) Send(message string) {
	fmt.Println("Telegram sent" + "--" + message)
}

//////////////////////////////////////////////////////////////
// Notification Abstraction (Abstraction Side of the Bridge)
//////////////////////////////////////////////////////////////

// Notification is the base struct that holds a Sender.
// It does not care HOW the message is sent (Email, SMS, etc).
// It only knows that it has a Sender capable of sending messages.
type Notification struct {
	Sender Sender
}

//////////////////////////////////////////////////////////////
// Refined Abstractions
//////////////////////////////////////////////////////////////

// AlertNotification represents an alert type message
// such as system failures or critical events.
type AlertNotification struct {
	Notification
}

// Notify formats the message as an ALERT
// and delegates the sending to the Sender implementation.
func (n *AlertNotification) Notify(message string) {
	n.Sender.Send("[ALERT] " + message)
}

// ReminderNotification represents reminder messages
// like meeting reminders or task notifications.
type ReminderNotification struct {
	Notification
}

// Notify formats the message as a REMINDER
// and sends it through the configured Sender.
func (n *ReminderNotification) Notify(message string) {
	n.Sender.Send("[REMINDER] " + message)
}

//////////////////////////////////////////////////////////////
// Application Entry Point
//////////////////////////////////////////////////////////////

func main() {

	// Create concrete sender implementations
	email := &EmailSender{}
	sms := &SmsSender{}
	telegram := &TelegramSender{}

	//////////////////////////////////////////////////////////
	// ALERT via EMAIL
	//////////////////////////////////////////////////////////

	alert := &AlertNotification{
		Notification{Sender: email},
	}

	alert.Notify("Server Is Down!!")

	//////////////////////////////////////////////////////////
	// REMINDER via SMS
	//////////////////////////////////////////////////////////

	reminder := &ReminderNotification{
		Notification{Sender: sms},
	}

	//////////////////////////////////////////////////////////
	// ALERT via TELEGRAM
	//////////////////////////////////////////////////////////

	alertWithTelegram := &AlertNotification{
		Notification{Sender: telegram},
	}

	alertWithTelegram.Notify("Server Is Down!!")

	//////////////////////////////////////////////////////////
	// REMINDER via TELEGRAM
	//////////////////////////////////////////////////////////

	reminderWithTelegram := &ReminderNotification{
		Notification{Sender: telegram},
	}

	reminderWithTelegram.Notify("Server Is Down!!")

	//////////////////////////////////////////////////////////
	// REMINDER via SMS
	//////////////////////////////////////////////////////////

	reminder.Notify("Meeting At 5 PM")
}
