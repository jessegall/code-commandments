<?php

namespace Shop\Catalog;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Resource;

/**
 * A product card sent to the shop front, with its badge set by the card's own code.
 */
final class ProductCardResource extends Resource
{
    #[Sinful(ReadonlyDataBodyProperty::class)]
    public readonly bool $onSale;

    public readonly string $badge;

    public function __construct(
        public readonly string $sku,
        public readonly int $priceCents,
        public readonly int $wasCents,
    ) {}

    public function priceLabel(string $currency): string
    {
        $label = number_format($this->priceCents / 100, 2).' '.$currency;
        if ($this->wasCents > $this->priceCents) {
            $label .= ' (was '.number_format($this->wasCents / 100, 2).')';
        }

        return $label;
    }
}

/**
 * A card whose properties are all promoted: Spatie passes them through the constructor, so readonly is right.
 */
#[Righteous(ReadonlyDataBodyProperty::class)]
final class ProductTileResource extends Resource
{
    public function __construct(
        public readonly string $sku,
        public readonly string $title,
    ) {}

    public function heading(): string
    {
        return strtoupper($this->title);
    }
}
