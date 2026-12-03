<?php

namespace Shop\Florist\Contracts;

/**
 * A vase a bouquet is put in.
 */
interface Vase
{
    public function holds(int $stems): bool;
}
