<?php

namespace Shop\Kennels;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Counts the walks the kennel staff owe the dogs staying today.
 */
final readonly class WalkRota
{
    /**
     * @param  list<KennelDog>  $dogs
     */
    #[Sinful(RepeatedLeadingCondition::class)]
    public function walksOwed(array $dogs): int
    {
        $walks = 0;
        foreach ($dogs as $dog) {
            if ($dog->boarding && $dog->walkedToday) {
                continue;
            }
            if ($dog->boarding && $dog->age > 12) {
                $walks++;

                continue;
            }
            $walks += 2;
        }

        return $walks;
    }
}
