<?php

namespace Shop\Ferries;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The part of a crossing between two piers, counted in piers along the route.
 */
final readonly class CrossingLeg
{
    #[Sinful(DecidedCondition::class)]
    public function stops(int $from, int $to): int
    {
        if ($from < 0 || $to < $from) {
            throw LegOffRoute::between($from, $to);
        }
        if ($to < $from) {
            return 0;
        }

        return $to - $from;
    }
}
