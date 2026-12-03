<?php

namespace Shop\Parcels;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The weight a parcel was given at the desk, held to what the carrier accepts.
 */
final readonly class ParcelWeighing
{
    private const int MAX_GRAMS = 31500;

    public function __construct(private int $grams) {}

    #[Sinful(RepeatedIfBody::class)]
    public function accept(): int
    {
        if ($this->grams <= 0) {
            throw ParcelOutOfRange::weighing($this->grams);
        }
        if ($this->grams > self::MAX_GRAMS) {
            throw ParcelOutOfRange::weighing($this->grams);
        }

        return $this->grams;
    }

    #[Fixed(RepeatedIfBody::class)]
    public function approve(): int
    {
        if ($this->grams <= 0 || $this->grams > self::MAX_GRAMS) {
            throw ParcelOutOfRange::weighing($this->grams);
        }

        return $this->grams;
    }
}
