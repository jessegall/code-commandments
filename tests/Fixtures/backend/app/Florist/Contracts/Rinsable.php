<?php

namespace Shop\Florist\Contracts;

/**
 * What is rinsed between one bouquet and the next.
 */
interface Rinsable
{
    public function dueAfter(int $days): bool;
}
