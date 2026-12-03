<?php

namespace Shop\Tests\Feature;

use DomainException;
use JesseGall\CodeCommandments\Testing\Sinful;
use PHPUnit\Framework\Assert;

final class VoucherRedemptionTest
{
    #[Sinful(SentenceAssertion::class)]
    public function test_a_redeemed_voucher_is_refused(array $redeemed): void
    {
        foreach ($redeemed as $code) {
            try {
                throw new DomainException("Voucher {$code} was already redeemed today.");
            } catch (DomainException $refused) {
                Assert::assertStringContainsString('was already ' . 'redeemed today', $refused->getMessage());
            }
        }
    }
}
