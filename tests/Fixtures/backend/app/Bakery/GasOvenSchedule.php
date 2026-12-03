<?php

namespace Shop\Bakery;

use JesseGall\CodeCommandments\Testing\Sinful;
use Shop\Bakery\Contracts\OvenScheduleContract;

/**
 * The gas ovens' hours, each taken for a whole batch.
 */
#[Sinful(LoneImplementationNamedAsInterface::class)]
final readonly class GasOvenSchedule implements OvenScheduleContract
{
    /**
     * @param  list<int>  $taken
     */
    public function __construct(private array $taken) {}

    public function nextFreeHour(int $after): int
    {
        $hour = $after + 1;
        while (in_array($hour, $this->taken, true)) {
            $hour++;
        }

        return $hour;
    }
}
