<?php

namespace Shop\Tasting;

use JesseGall\CodeCommandments\Testing\Sinful;
use Shop\Tasting\Contracts\TastingNotes;

/**
 * The tasting notes kept from earlier tastings, by wine.
 */
#[Sinful(LoneImplementationNamedOtherwise::class)]
final readonly class StoredTastingNotes implements TastingNotes
{
    /**
     * @param  array<string, int>  $scores
     */
    public function __construct(private array $scores) {}

    public function scoreOf(string $wine): int
    {
        return $this->scores[$wine] ?? 0;
    }
}
