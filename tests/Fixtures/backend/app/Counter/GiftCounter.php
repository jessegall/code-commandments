<?php

namespace Shop\Counter;

use Shop\Bakery\Contracts\OvenScheduleContract;
use Shop\Florist\Contracts\BouquetPricerInterface;
use Shop\Florist\Contracts\Rinsable;
use Shop\Florist\Contracts\Vase;
use Shop\Tasting\Contracts\TastingNotes;
use Shop\Tasting\Contracts\WineCellar;

/**
 * The counter that puts a gift together from the shop's departments.
 */
final readonly class GiftCounter
{
    public function __construct(
        private WineCellar $cellar,
        private TastingNotes $notes,
        private OvenScheduleContract $ovens,
        private BouquetPricerInterface $bouquets,
        private Vase $vase,
        private Rinsable $rinsing,
    ) {}

    /**
     * @return array{bottles: bool, score: int, ready: int, flowers: int, fits: bool, rinse: bool}
     */
    public function gift(string $wine, int $hour, string $flower, int $stems, int $days): array
    {
        return [
            'bottles' => $this->cellar->takes($hour, $wine),
            'score' => $this->notes->scoreOf($wine),
            'ready' => $this->ovens->nextFreeHour($hour),
            'flowers' => $this->bouquets->priceOf($flower, $stems) + $this->bouquets->wrappingFor($stems),
            'fits' => $this->vase->holds($stems),
            'rinse' => $this->rinsing->dueAfter($days),
        ];
    }
}
