<?php

namespace Shop\Florist;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Wraps bouquets at the counter and keeps count of the wrapping it used.
 */
final class BouquetWrap
{
    private int $wrapped = 0;

    private int $sheets = 0;

    #[Sinful(DuplicatedBranchHead::class)]
    public function sheetsFor(int $stems): int
    {
        if ($stems > 12) {
            $this->wrapped++;
            $this->sheets += 2;
        } else {
            $this->wrapped++;
            $this->sheets += 1;
        }

        return $this->sheets;
    }

    #[Fixed(DuplicatedBranchHead::class)]
    public function paperFor(int $stems): int
    {
        $this->wrapped++;
        if ($stems > 12) {
            $this->sheets += 2;
        } else {
            $this->sheets += 1;
        }

        return $this->sheets;
    }

    #[Righteous(DuplicatedBranchHead::class)]
    public function restock(int $delivered): int
    {
        if ($this->wrapped > $delivered) {
            $this->wrapped = 0;
            $this->sheets -= $delivered;
        } else {
            $this->wrapped = 0;
            $this->sheets += $delivered;
        }

        return $this->sheets;
    }
}
