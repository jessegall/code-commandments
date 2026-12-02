<?php

namespace Shop\Reporting;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Data;

/**
 * The sales overview a controller returns: its period label is filled in by Spatie after construction.
 */
final class SalesOverviewPage extends Data
{
    #[Sinful(ReadonlyDataBodyProperty::class)]
    public readonly string $periodLabel;

    /**
     * @param  list<int>  $dailyCents
     */
    public function __construct(
        public readonly array $dailyCents,
    ) {}

    public function totalCents(): int
    {
        return array_sum($this->dailyCents);
    }
}

/**
 * The FIX for {@see SalesOverviewPage}: the body property Spatie fills is not readonly.
 */
final class FilledSalesOverviewPage extends Data
{
    #[Fixed(ReadonlyDataBodyProperty::class)]
    public string $periodLabel;

    /**
     * @param  list<int>  $dailyCents
     */
    public function __construct(
        public readonly array $dailyCents,
    ) {}

    public function bestDayCents(): int
    {
        return max([0, ...$this->dailyCents]);
    }
}
