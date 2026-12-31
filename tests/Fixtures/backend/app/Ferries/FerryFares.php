<?php

namespace Shop\Ferries;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The price of one crossing, in cents.
 */
final readonly class CrossingFare
{
    private function __construct(public int $cents) {}

    public static function of(int $cents): self
    {
        return new self($cents);
    }

    public function times(int $count): self
    {
        return new self($this->cents * $count);
    }
}

/**
 * The fares a ferry desk quotes for a crossing and its return.
 */
final class FerryFares
{
    /**
     * @return array{out: CrossingFare, back: CrossingFare}
     */
    #[Sinful(RepeatedStaticFactory::class)]
    public function returnTrip(int $cents): array
    {
        $out = CrossingFare::of($cents);

        return ['out' => $out, 'back' => CrossingFare::of($cents)];
    }

    /**
     * @return array{out: CrossingFare, back: CrossingFare}
     */
    #[Fixed(RepeatedStaticFactory::class)]
    public function heldReturnTrip(int $cents): array
    {
        $fare = CrossingFare::of($cents);

        return ['out' => $fare, 'back' => $fare];
    }

    #[Righteous(RepeatedStaticFactory::class)]
    public function forVehicles(int $cents, int $vehicles): CrossingFare
    {
        if ($vehicles > 0) {
            return CrossingFare::of($cents)->times($vehicles + 1);
        }

        return CrossingFare::of($cents);
    }

    /**
     * @param  list<int>  $crossings
     * @param  list<int>  $returns
     */
    #[Righteous(RepeatedStaticFactory::class)]
    public function dayTotal(array $crossings, array $returns): int
    {
        $total = 0;

        foreach ($crossings as $cents) {
            $total += CrossingFare::of($cents)->times(2)->cents;
        }

        foreach ($returns as $cents) {
            $total -= CrossingFare::of($cents)->cents;
        }

        return $total;
    }
}
