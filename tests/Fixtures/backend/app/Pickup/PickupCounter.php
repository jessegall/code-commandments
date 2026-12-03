<?php

namespace Shop\Pickup;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The counter where customers collect their orders, and how long they wait at it.
 */
final class PickupCounter
{
    public function __construct(
        private bool $open,
        private readonly int $staff,
        private readonly PickupWindow $window,
    ) {}

    #[Sinful(DecidedCondition::class)]
    public function waitMinutes(int $queue): int
    {
        if (! $this->open) {
            throw PickupClosed::now();
        }

        if ($this->open && $queue > $this->staff * 4) {
            return 20;
        }

        return 5;
    }

    #[Fixed(DecidedCondition::class)]
    public function expectedWait(int $queue): int
    {
        if (! $this->open) {
            throw PickupClosed::now();
        }

        if ($queue > $this->staff * 4) {
            return 20;
        }

        return 5;
    }

    #[Righteous(DecidedCondition::class)]
    public function staffed(int $hour): bool
    {
        if (! $this->open) {
            return false;
        }

        $this->open = ! $this->window->closedAt($hour);
        if ($this->open && $this->staff > 0) {
            return true;
        }

        return false;
    }
}
