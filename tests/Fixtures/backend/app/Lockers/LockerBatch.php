<?php

namespace Shop\Lockers;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A locker code longer than a locker's keypad takes.
 */
final class LockerCodeTooLong extends \InvalidArgumentException
{
    public static function for(string $code): self
    {
        return new self(sprintf('Locker code %s is longer than eight characters.', $code));
    }
}

/**
 * The parcels a courier drops into a row of lockers in one round.
 */
final class LockerBatch
{
    /**
     * @param  list<string>  $codes
     */
    public function __construct(private readonly array $codes) {}

    #[Sinful(GuardNotNamedAssert::class)]
    public function ensureEveryCodeIsShort(): void
    {
        foreach ($this->codes as $code) {
            if (strlen($code) > 8) {
                throw LockerCodeTooLong::for($code);
            }
        }
    }

    public function count(): int
    {
        return count($this->codes);
    }
}
