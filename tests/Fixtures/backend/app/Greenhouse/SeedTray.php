<?php

namespace Shop\Greenhouse;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A tray of seeds a grower sows: its cells and the seed sown in each.
 */
final class SeedTray
{
    /**
     * @var array<int, string>
     */
    private array $cells = [];

    #[Sinful(NameRepeatsContext::class)]
    public function sow(string $seedVarietyCode, int $cell): void
    {
        $this->cells[$cell] = $seedVarietyCode;
    }

    #[Righteous(NameRepeatsContext::class)]
    public function moveTo(GreenhouseClimate $greenhouseClimate, int $cell): string
    {
        $greenhouseClimate->keepWarmAt(14);

        return $this->cells[$cell] ?? '';
    }
}
