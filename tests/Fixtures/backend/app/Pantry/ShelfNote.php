<?php

namespace Shop\Pantry;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The note a pantry shelf carries: what it holds and, when it runs low, a warning.
 */
final readonly class ShelfNote
{
    public function __construct(private string $item, private int $left, private int $low) {}

    /**
     * @return array<string, string>
     */
    #[Sinful(SingleKeySpread::class)]
    public function lines(): array
    {
        return ['item' => $this->item, ...$this->warning()];
    }

    /**
     * @return array<string, string>
     */
    private function warning(): array
    {
        $warning = [];

        if ($this->left <= $this->low) {
            $warning['warning'] = sprintf('Only %d left', $this->left);
        }

        return $warning;
    }
}
