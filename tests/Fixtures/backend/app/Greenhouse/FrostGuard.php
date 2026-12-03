<?php

namespace Shop\Greenhouse;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Decides how hard the greenhouse heats on a cold night, and closes the roof when the wind rises.
 */
final class FrostGuard
{
    public function __construct(
        private bool $roofOpen,
        private readonly bool $windy,
        private readonly int $trays,
    ) {}

    #[Sinful(RepeatedLeadingCondition::class)]
    public function heating(float $celsius, int $hour): int
    {
        $watts = 0;
        if ($celsius < 2.0 && $hour >= 18) {
            $watts += 400;
        }
        if ($celsius < 2.0 && $this->trays > 0) {
            $watts += 200 * $this->trays;
        }
        if ($celsius < 2.0 && ($this->windy || $hour < 6)) {
            $watts += 300;
        }

        return $watts;
    }

    #[Righteous(RepeatedLeadingCondition::class)]
    public function shelter(float $celsius): bool
    {
        if ($this->roofOpen && $this->windy) {
            $this->roofOpen = false;
        }
        if ($this->roofOpen && $celsius < 2.0) {
            return false;
        }

        return true;
    }
}
