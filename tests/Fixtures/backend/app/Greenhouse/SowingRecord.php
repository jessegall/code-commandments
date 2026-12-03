<?php

namespace Shop\Greenhouse;

/**
 * Whether a tray was sown, and how many days ago.
 */
final readonly class SowingRecord
{
    public function __construct(
        public bool $sown,
        public int $daysSown,
    ) {}
}
