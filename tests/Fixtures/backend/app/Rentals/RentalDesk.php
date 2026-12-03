<?php

namespace Shop\Rentals;

use DomainException;
use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A deposit a rental desk books before it hands an item out.
 */
final class DepositBook
{
    public function book(string $rental, int $cents): bool
    {
        return $cents > 0 && $rental !== '';
    }
}

/**
 * A rental whose deposit is missing or too small to hand the item out.
 */
final class DepositShort extends DomainException
{
    public static function missing(): self
    {
        return new self('No deposit was paid.');
    }

    public static function below(int $askedCents): self
    {
        return new self(sprintf('A deposit of %d cents is due.', $askedCents));
    }

    public static function unbooked(string $rental): self
    {
        return new self(sprintf('The deposit for %s was not booked.', $rental));
    }
}

/**
 * The desk that hands rentals out once their deposit is paid.
 */
final class RentalDesk
{
    public function __construct(private readonly DepositBook $deposits) {}

    #[Sinful(GuardNotNamedAssert::class)]
    public function requireDeposit(int $paidCents): void
    {
        if ($paidCents <= 0) {
            throw DepositShort::missing();
        }
    }

    #[Fixed(GuardNotNamedAssert::class)]
    public function assertDepositCovers(int $paidCents, int $askedCents): void
    {
        if ($paidCents < $askedCents) {
            throw DepositShort::below($askedCents);
        }
    }

    #[Righteous(GuardNotNamedAssert::class)]
    public function checkIn(string $rental, int $cents): void
    {
        if (! $this->deposits->book($rental, $cents)) {
            throw DepositShort::unbooked($rental);
        }
    }
}
