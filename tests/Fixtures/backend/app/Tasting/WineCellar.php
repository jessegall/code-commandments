<?php

namespace Shop\Tasting;

use JesseGall\CodeCommandments\Testing\Sinful;
use Shop\Tasting\Contracts\WineCellar as WineCellarContract;

/**
 * The cellar's racks: red lies in the deep racks, white and rosé in the cool ones.
 */
#[Sinful(LoneImplementationNamedAsInterface::class)]
final readonly class WineCellar implements WineCellarContract
{
    public function __construct(private int $deepRacks, private int $coolRacks, private int $perRack) {}

    public function takes(int $bottles, string $colour): bool
    {
        $racks = match ($colour) {
            'red' => $this->deepRacks,
            'white', 'rose' => $this->coolRacks,
            default => 0,
        };

        return $bottles <= $racks * $this->perRack;
    }
}
