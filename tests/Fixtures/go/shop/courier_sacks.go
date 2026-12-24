package shop

import "errors"

var errSackOpen = errors.New("the sack is still open")

// SackState is how far a courier's sack is on its way out of the building.
type SackState int

const (
	SackFilling SackState = iota
	SackTied
)

type DepotAddress struct{ City string }

type Depot struct{ Address DepotAddress }

type Courier struct{ Depot Depot }

type Sack struct {
	State   SackState
	Courier Courier
	grams   []int
}

func (s *Sack) Tie() { s.State = SackTied }

func (s *Sack) Hang() error {
	if s.State != SackTied {
		return errSackOpen
	}
	s.grams = nil
	return nil
}

func (s *Sack) weighs() int {
	total := 0
	for _, each := range s.grams {
		total += each
	}
	return total
}

func loadVan(waiting []*Sack, limit int) (heaviest int) {
	for _, sack := range waiting {
		heaviest = max(heaviest, sack.weighs())
		if heaviest > limit {
			break
		}
		// @sin GuardBesideTransition
		if sack.State == SackTied {
			panic("somebody tied this sack before it was weighed")
		}
		sack.Tie()
	}
	return heaviest
}

// @righteous GuardBesideTransition
func hangAll(tied []*Sack) error {
	for _, sack := range tied {
		if err := sack.Hang(); err != nil {
			return err
		}
	}
	return nil
}

func goesTo(sacks map[string]Sack, city string) bool {
	for _, sack := range sacks {
		// @sin TrainWreck
		if sack.Courier.Depot.Address.City == city {
			return true
		}
	}
	return false
}
