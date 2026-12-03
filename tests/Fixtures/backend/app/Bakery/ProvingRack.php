<?php

namespace Shop\Bakery;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Counts the trays on the proving rack that are ready for the oven.
 */
final readonly class ProvingRack
{
    /**
     * @param  list<int>  $minutesProved
     */
    #[Sinful(RepeatedIfBody::class)]
    public function readyTrays(array $minutesProved, int $needed): int
    {
        $ready = 0;
        foreach ($minutesProved as $minutes) {
            if ($minutes < $needed) {
                continue;
            }
            if ($minutes > $needed * 2) {
                continue;
            }
            $ready++;
        }

        return $ready;
    }
}
