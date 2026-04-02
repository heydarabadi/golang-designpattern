package main

import "fmt"

//////////////////////////////////////////////////////////
//                  TARGET INTERFACE
//////////////////////////////////////////////////////////

// PaymentGateway is the interface that the entire application depends on.
// The rest of the system ONLY knows about the Pay() method.
// Any payment provider (Stripe, PayPal, Zarinpal, etc.) must adapt to this interface.
// This is the core idea of the Adapter Pattern:
// "Make an incompatible interface look like another interface the client expects."
type PaymentGateway interface {
	Pay(amount float64) error
}

//////////////////////////////////////////////////////////
//                     ADAPTEES
//     (These are external SDKs; we cannot modify them)
//////////////////////////////////////////////////////////

// StripeSdk represents an external payment provider.
// Notice it does NOT follow our PaymentGateway interface.
type StripeSdk struct{}

func (stripe *StripeSdk) MakePayment(amount float64) error {
	fmt.Println("Stripe payment:", amount)
	return nil
}

// PayPalSdk has a different method name, so it is also incompatible.
type PayPalSdk struct{}

func (payPal *PayPalSdk) Process(amount float64) error {
	fmt.Println("PayPal payment:", amount)
	return nil
}

// ZarinPalSdk is also incompatible with our application's interface.
type ZarinPalSdk struct{}

func (zarinPal *ZarinPalSdk) RequestPayment(amount float64) error {
	fmt.Println("ZarinPal payment:", amount)
	return nil
}

//////////////////////////////////////////////////////////
//                     ADAPTERS
//  These wrap the SDKs and make them match our interface
//  The whole idea: Convert Pay() -> SDK-specific methods
//////////////////////////////////////////////////////////

// StripeAdapter converts our Pay() method to Stripe's MakePayment()
type StripeAdapter struct {
	stripe *StripeSdk
}

// Pay translates request into Stripe's internal API call.
// This is the "Adapter" in action.
func (a *StripeAdapter) Pay(amount float64) error {
	return a.stripe.MakePayment(amount)
}

// PayPalAdapter converts Pay() to PayPal's Process()
type PayPalAdapter struct {
	paypal *PayPalSdk
}

func (a *PayPalAdapter) Pay(amount float64) error {
	return a.paypal.Process(amount)
}

// ZarinPalAdapter converts Pay() into Zarinpal's RequestPayment()
type ZarinPalAdapter struct {
	zarinpal *ZarinPalSdk
}

func (a *ZarinPalAdapter) Pay(amount float64) error {
	return a.zarinpal.RequestPayment(amount)
}

//////////////////////////////////////////////////////////
//                        MAIN
//   The application chooses a provider at runtime
//   but ALWAYS works with PaymentGateway interface
//////////////////////////////////////////////////////////

func main() {

	// This could come from config file, env, or database in real applications.
	provider := "stripe"

	// Our system will talk only through this interface.
	var gateway PaymentGateway

	// Here we plug in the correct adapter based on configuration.
	// Notice how the application does NOT depend on any SDK directly.
	switch provider {
	case "stripe":
		gateway = &StripeAdapter{stripe: &StripeSdk{}}

	case "paypal":
		gateway = &PayPalAdapter{paypal: &PayPalSdk{}}

	case "zarinpal":
		gateway = &ZarinPalAdapter{zarinpal: &ZarinPalSdk{}}
	}

	// The application calls Pay()
	// It does NOT know which provider is behind the scenes.
	err := gateway.Pay(250000)
	if err != nil {
		return
	}
}
