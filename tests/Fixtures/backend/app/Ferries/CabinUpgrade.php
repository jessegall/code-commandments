<?php

namespace Shop\Ferries;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Whether a passenger may move up to a cabin on a crossing, and the berths it still has.
 */
final class CabinUpgrade
{
    public function __construct(
        private int $berths,
        private readonly bool $overnight,
        private readonly bool $pets,
    ) {}

    #[Sinful(RepeatedIfBody::class)]
    public function allowedFor(int $passengers, bool $withPet): bool
    {
        if (! $this->overnight) {
            return false;
        }
        if ($withPet && ! $this->pets) {
            return false;
        }

        return $passengers <= $this->berths;
    }

    #[Righteous(RepeatedIfBody::class)]
    public function book(int $passengers): int
    {
        if ($passengers > 0) {
            $this->berths--;
        }
        if ($passengers > 1) {
            $this->berths--;
        }

        return $this->berths;
    }
}
