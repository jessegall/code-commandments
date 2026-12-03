<?php

namespace Shop\Ferries;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A crossing booked for a vehicle, which a boarding pass names by its deck.
 */
final readonly class CrossingFareClass
{
    public function __construct(public string $deck) {}
}

/**
 * The pass a ferry passenger boards with.
 */
final readonly class BoardingPass
{
    private function __construct(public string $deck, public string $seat) {}

    #[Sinful(NameRepeatsContext::class)]
    public static function forSeat(string $seatRowLetter, int $seatNumber): self
    {
        return new self('upper', $seatRowLetter.$seatNumber);
    }

    #[Righteous(NameRepeatsContext::class)]
    public static function forCrossing(string $crossingFareClass): self
    {
        return new self($crossingFareClass, 'any');
    }
}
