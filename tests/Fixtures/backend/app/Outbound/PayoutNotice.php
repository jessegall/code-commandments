<?php

namespace Shop\Outbound;

use Illuminate\Http\Client\PendingRequest;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The notice a payment provider gets when the shop pays sellers out.
 */
final class PayoutNotice
{
    private const int BATCH_SELLER_LIMIT = 50;

    public function __construct(private readonly PendingRequest $payments) {}

    /**
     * @param  list<string>  $sellers
     */
    #[Sinful(SharedRequestMethod::class)]
    public function announce(array $sellers): void
    {
        if (count($sellers) > self::BATCH_SELLER_LIMIT) {
            $this->payments->timeout(30)->post('payouts/batch', ['sellers' => $sellers]);
        } else {
            $this->payments->withToken('payouts')->post('payouts', ['sellers' => $sellers]);
        }
    }

    /**
     * @param  list<string>  $sellers
     */
    #[Righteous(SharedRequestMethod::class)]
    public function announceEach(array $sellers): void
    {
        foreach ($sellers as $seller) {
            $this->payments->post('payouts', ['seller' => $seller]);
        }
    }
}
