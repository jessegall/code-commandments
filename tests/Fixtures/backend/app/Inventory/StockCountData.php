<?php

namespace Shop\Inventory;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Dto;

/**
 * A shelf count the warehouse scanner uploaded, compared with the books and dropped.
 */
#[Sinful(DtoNamedData::class)]
abstract class StockCountData extends Dto
{
    abstract public function counted(): int;

    public function shortfall(int $booked): int
    {
        return max(0, $booked - $this->counted());
    }
}

/**
 * A stock level the shop sends to the storefront, so its Data suffix is honest.
 */
#[Righteous(DtoNamedData::class)]
final class StockLevelData extends Data
{
    public function __construct(
        public readonly string $sku,
        public readonly int $available,
    ) {}
}
