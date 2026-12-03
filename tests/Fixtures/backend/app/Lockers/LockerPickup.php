<?php

namespace Shop\Lockers;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Opens a locker for the customer who brings its pickup code, by keypad while the locker is offline.
 */
final readonly class LockerPickup
{
    public function __construct(
        private Locker $locker,
        private bool $online,
        private bool $keypad,
        private string $keypadCode,
        private string $code,
    ) {}

    #[Sinful(RepeatedLeadingCondition::class)]
    public function open(string $code): bool
    {
        if (! $this->online && ! $this->keypad) {
            throw LockerOffline::at($this->locker->site);
        }

        if (! $this->online && $this->keypadCode === $code) {
            return true;
        }

        return $this->code === $code;
    }

    #[Fixed(RepeatedLeadingCondition::class)]
    public function unlock(string $code): bool
    {
        if (! $this->online) {
            if (! $this->keypad) {
                throw LockerOffline::at($this->locker->site);
            }

            if ($this->keypadCode === $code) {
                return true;
            }
        }

        return $this->code === $code;
    }
}
