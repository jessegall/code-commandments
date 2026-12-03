<?php

namespace Shop\Warranty;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A warranty claim made before the sale, or late for a product nobody registered.
 */
final class ClaimOutsideWindow extends \DomainException
{
    public static function beforeSale(): self
    {
        return new self('A claim cannot come before the sale.');
    }

    public static function unregisteredAfter(int $days): self
    {
        return new self(sprintf('A claim after %d days needs a registered product.', $days));
    }
}

/**
 * The days within which a shopper may claim on a warranty, counted from the day of sale.
 */
final class WarrantyClaimWindow
{
    public function __construct(private readonly int $days) {}

    #[Sinful(GuardNotNamedAssert::class)]
    public function refuseOutsideWindow(int $daysSinceSale, bool $isRegistered): void
    {
        if ($daysSinceSale < 0) {
            throw ClaimOutsideWindow::beforeSale();
        } elseif ($daysSinceSale > $this->days && ! $isRegistered) {
            throw ClaimOutsideWindow::unregisteredAfter($this->days);
        }
    }

    public function days(): int
    {
        return $this->days;
    }
}
