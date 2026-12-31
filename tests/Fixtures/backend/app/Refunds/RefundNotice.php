<?php

namespace Shop\Refunds;

use JesseGall\CodeCommandments\Sins\Backend\FeatureEnvy;
use JesseGall\CodeCommandments\Testing\Righteous;
use PhpOption\Option;

/**
 * Money that goes back to a customer, with the reason the shop gave when it gave one.
 */
final readonly class PaidRefund
{
    /**
     * @param  Option<string>  $reason
     */
    public function __construct(public int $cents, public Option $reason) {}

    public function isWhole(): bool
    {
        return $this->cents % 100 === 0;
    }
}

/**
 * The words a customer reads about a refund.
 */
final class RefundNotice
{
    #[Righteous(FeatureEnvy::class)]
    public function wordsFor(PaidRefund $refund): string
    {
        foreach ($refund->reason as $reason) {
            return "Refunded: {$reason}";
        }

        return 'Refunded';
    }
}
