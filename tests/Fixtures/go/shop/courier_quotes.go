package shop

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CourierQuote is what a courier asks for a parcel.
type CourierQuote struct {
	Courier string
	Cents   int
}

// QuoteFor asks the courier for its price.
func QuoteFor(parcel string) (CourierQuote, error) {
	var quote CourierQuote
	// @sin UncheckedReply
	reply, err := http.Get("https://courier.test/quote/" + parcel)
	if err != nil {
		return quote, fmt.Errorf("asking a quote for %s: %w", parcel, err)
	}
	defer reply.Body.Close()

	return quote, json.NewDecoder(reply.Body).Decode(&quote)
}

// QuoteRefused is a courier that answered with another status than OK.
type QuoteRefused struct{ Status int }

func (r QuoteRefused) Error() string { return fmt.Sprintf("the courier answered %d", r.Status) }

// CheckedQuote asks the courier for its price and says by name when it was refused.
//
// @fixed UncheckedReply
func CheckedQuote(parcel string) ([]byte, error) {
	reply, err := http.Get("https://courier.test/quote/" + parcel)
	if err != nil {
		return nil, fmt.Errorf("asking a quote for %s: %w", parcel, err)
	}
	defer reply.Body.Close()
	if reply.StatusCode != http.StatusOK {
		return nil, QuoteRefused{Status: reply.StatusCode}
	}

	return io.ReadAll(reply.Body)
}
