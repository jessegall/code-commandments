<?php

namespace Shop\Darkroom;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A paper size a print is made on, read from its code.
 */
final readonly class PaperSize
{
    private function __construct(public int $longEdge) {}

    public static function parse(string $code): self
    {
        return new self(strlen($code) * 100);
    }

    public function isLarge(): bool
    {
        return $this->longEdge > 300;
    }

    public function surcharge(): int
    {
        return intdiv($this->longEdge, 10);
    }
}

/**
 * The prints of one order, kept in the order they are added.
 */
final class PrintQueue
{
    public int $printed = 0;

    public static function for(string $order): self
    {
        return new self();
    }
}

/**
 * What a darkroom charges on top of a print for its paper.
 */
final class PrintSurcharge
{
    #[Sinful(RepeatedStaticFactory::class)]
    public function forPaper(string $code): int
    {
        if (PaperSize::parse($code)->isLarge()) {
            return 250;
        }

        return PaperSize::parse($code)->surcharge();
    }

    /**
     * @return array{PrintQueue, PrintQueue}
     */
    #[Righteous(RepeatedStaticFactory::class)]
    public function queuesFor(string $order): array
    {
        return [PrintQueue::for($order), PrintQueue::for($order)];
    }
}
