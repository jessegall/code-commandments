<?php

namespace Shop\Tasting\Contracts;

/**
 * Where a tasting finds room for the bottles it takes in.
 */
interface WineCellar
{
    public function takes(int $bottles, string $colour): bool;
}
