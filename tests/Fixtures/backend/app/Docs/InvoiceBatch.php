<?php

namespace Shop\Docs;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The invoices a bookkeeper sends out in one batch.
 */
final class InvoiceBatch
{
    /**
     * @param  list<int>  $totals
     */
    public function __construct(private readonly array $totals) {}

    #[Sinful(NarratedSteps::class)]
    public function largest(): int
    {
        $largest = 0;
        foreach ($this->totals as $total) {
            $largest = max($largest, $total);
        }

        // Here we loop over the totals once and keep the largest.
        return $largest;
    }
}
