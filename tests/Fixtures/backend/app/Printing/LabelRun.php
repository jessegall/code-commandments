<?php

namespace Shop\Printing;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * Sends a run of shipping labels to the label printer.
 */
final readonly class LabelRun
{
    public function __construct(private LabelFeed $feed) {}

    #[Sinful(DuplicatedBranchHead::class)]
    public function print(int $copies): void
    {
        if ($copies > 50) {
            $this->feed->wake();
            $this->feed->duplex($copies);
        } elseif ($copies > 1) {
            $this->feed->wake();
            $this->feed->batch($copies);
        } else {
            $this->feed->wake();
            $this->feed->single();
        }
    }
}
