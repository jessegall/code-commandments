<?php

namespace Shop\Bakery\Contracts;

/**
 * When the ovens are free to bake a batch.
 */
interface OvenScheduleContract
{
    public function nextFreeHour(int $after): int;
}
