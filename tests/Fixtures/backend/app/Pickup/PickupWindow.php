<?php

namespace Shop\Pickup;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The hours in which a customer may collect an order from the counter.
 */
final readonly class PickupWindow
{
    public function __construct(private int $opensAt, private int $closesAt) {}

    #[Sinful(NegatedCondition::class)]
    public function closedAt(int $hour): bool
    {
        return ! ($hour < $this->closesAt) || $hour < $this->opensAt;
    }

    #[Fixed(NegatedCondition::class)]
    public function shutAt(int $hour): bool
    {
        return $hour >= $this->closesAt || $hour < $this->opensAt;
    }
}
