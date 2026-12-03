<?php

namespace Shop\Greenhouse;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Counts the seed trays that are ready to be planted out.
 */
final readonly class TransplantList
{
    /**
     * @param  list<SowingRecord>  $trays
     */
    #[Sinful(DecidedCondition::class)]
    #[Sinful(RepeatedIfBody::class)]
    public function readyToPlant(array $trays, int $days): int
    {
        $ready = 0;
        foreach ($trays as $tray) {
            if (! $tray->sown) {
                continue;
            }
            if (! $tray->sown || $tray->daysSown < $days) {
                continue;
            }
            $ready++;
        }

        return $ready;
    }
}
