<?php

namespace Shop\Tests\Feature;

use JesseGall\CodeCommandments\Testing\Sinful;
use PHPUnit\Framework\TestCase;

final class ParcelLookupTest extends TestCase
{
    private array $labels = ['PX-1' => 'printed'];

    #[Sinful(AbsenceAfterFixedWait::class)]
    public function test_a_cancelled_parcel_has_no_label(): void
    {
        unset($this->labels['PX-1']);
        $cancelled = match (true) {
            isset($this->labels['PX-1']) => $this->labels['PX-1'],
            default => null,
        };

        usleep(5000);
        $this->assertNull($cancelled);
    }
}
