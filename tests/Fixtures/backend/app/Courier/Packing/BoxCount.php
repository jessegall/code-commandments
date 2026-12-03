<?php

namespace Shop\Courier\Packing;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Counts the boxes a consignment needs, fragile goods taking twice the room.
 */
final readonly class BoxCount
{
    /**
     * @param  list<int>  $quantities
     */
    #[Sinful(DuplicatedBranchHead::class)]
    public function boxes(array $quantities, bool $fragile): int
    {
        $boxes = 0;
        foreach ($quantities as $quantity) {
            if ($fragile) {
                $boxes += 1;
                $boxes += $quantity * 2;
            } else {
                $boxes += 1;
                $boxes += $quantity;
            }
        }

        return $boxes;
    }
}
