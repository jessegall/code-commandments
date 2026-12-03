<?php

namespace Shop\Kennels;

/**
 * A dog in the kennel today: whether it boards overnight, whether it has been walked, and its age in years.
 */
final readonly class KennelDog
{
    public function __construct(
        public bool $boarding,
        public bool $walkedToday,
        public int $age,
    ) {}
}
