// Copyright 2018-2026 Johannes Weigend, Johannes  Siedersleben
// Licensed under the Apache License, Version 2.0

// Package client contains sample code for the mail components.
package client

import (
	"github.com/jweigend/concepts-of-programming-languages/oop/mail"
	"github.com/jweigend/concepts-of-programming-languages/oop/mail/util"
)

// Registry is the central configuration for the service locator
var Registry = util.NewRegistry()

// SendMail sends a mail to a receiver.
func SendMail(address, message string) {

	// Get the registered implementation of the mail.Sender interface.
	var sender = Registry.Get("mail.Sender").(mail.Sender)

	mailaddrs := mail.Address{Address: address}
	sender.SendMail(mailaddrs, message)
}

// EOF OMIT
