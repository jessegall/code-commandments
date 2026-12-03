<?php

namespace Shop\Docs;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The refunds a till pays back at the end of a day.
 */
final class RefundRun
{
    /**
     * @var array<string, int>
     */
    private array $paid = [];

    #[Sinful(NarratedSteps::class)]
    public function payBack(string $order, int $cents): int
    {
        // First, the order's refund is recorded. Then we hand back what is left of the float.
        $this->paid[$order] = $cents;

        return array_sum($this->paid);
    }

    /**
     * The first refund a till pays, and the last it may reverse.
     */
    #[Righteous(NarratedSteps::class)]
    public function earliest(): ?string
    {
        return array_key_first($this->paid);
    }
}
