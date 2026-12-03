<?php

namespace Shop\Deposits;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The deposit a returned crate earns back, paid out at the till.
 */
final class DepositRefund
{
    private int $paidCents = 0;

    #[Sinful(NegatedCondition::class)]
    public function pay(int $cents, string $crate): void
    {
        while (! ($this->paidCents === $cents)) {
            $this->paidCents += min(100, $cents - $this->paidCents);
        }
        $this->paidCents = $crate === '' ? 0 : $this->paidCents;
    }

    #[Righteous(NegatedCondition::class)]
    public function isDeposit(object $item): bool
    {
        return ! $item instanceof self && ! ($this->paidCents <=> 0);
    }
}
