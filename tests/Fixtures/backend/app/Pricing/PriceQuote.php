<?php

namespace Shop\Pricing;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Dto;

/**
 * A quote worked out from a net amount: its currency is filled in by the constructor body.
 */
final class PriceQuote extends Dto
{
    #[Sinful(MutableDtoProperty::class)]
    public string $currency;

    public readonly int $grossCents;

    public function __construct(
        public readonly int $netCents,
        string $country,
    ) {
        $this->currency = $country === 'GB' ? 'GBP' : 'EUR';
        $this->grossCents = intdiv($netCents * 121, 100);
    }

    public function vatCents(): int
    {
        return $this->grossCents - $this->netCents;
    }
}

/**
 * A readonly class: the language makes every property readonly, so none is written so.
 */
#[Righteous(MutableDtoProperty::class)]
final readonly class DiscountQuote extends Dto
{
    public function __construct(
        public int $percent,
        public string $reason,
    ) {}

    public function appliesTo(int $cents): int
    {
        return intdiv($cents * (100 - $this->percent), 100);
    }
}
