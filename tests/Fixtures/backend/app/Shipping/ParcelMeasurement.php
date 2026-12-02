<?php

namespace Shop\Shipping;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Dto;

/**
 * A parcel's size and weight, built once with `new` and handed to the carrier.
 */
final class ParcelMeasurement extends Dto
{
    public function __construct(
        public readonly int $lengthMm,
        public readonly int $widthMm,
        public readonly int $heightMm,
        #[Sinful(MutableDtoProperty::class)]
        public int $weightGrams,
    ) {}

    public function band(): string
    {
        return match (true) {
            $this->weightGrams <= 2_000 && $this->heightMm <= 80 => 'small',
            $this->weightGrams <= 10_000 => 'medium',
            default => 'large',
        };
    }

    public function volumetricGrams(): int
    {
        return intdiv($this->lengthMm * $this->widthMm * $this->heightMm, 5_000);
    }
}

/**
 * The FIX for {@see ParcelMeasurement}: every property readonly.
 */
final class SealedParcelMeasurement extends Dto
{
    public function __construct(
        public readonly int $lengthMm,
        #[Fixed(MutableDtoProperty::class)]
        public readonly int $weightGrams,
    ) {}
}
