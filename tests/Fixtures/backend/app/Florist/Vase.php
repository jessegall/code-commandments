<?php

namespace Shop\Florist;

use JesseGall\CodeCommandments\Testing\Righteous;
use Shop\Florist\Contracts\Rinsable;
use Shop\Florist\Contracts\Vase as VaseContract;

/**
 * The glass vase of the counter, rinsed every few days.
 */
#[Righteous(LoneImplementationNamedAsInterface::class)]
final readonly class Vase implements VaseContract, Rinsable
{
    public function __construct(private int $neckStems, private int $rinseDays) {}

    public function holds(int $stems): bool
    {
        return $stems <= $this->neckStems;
    }

    public function dueAfter(int $days): bool
    {
        return $days >= $this->rinseDays;
    }
}
