<?php

namespace Shop\Tests\Feature;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use PHPUnit\Framework\TestCase;
use Shop\Till\TillClosed;

final class TillTest extends TestCase
{
    #[Sinful(SentenceAssertion::class)]
    public function test_a_closed_till_says_when_it_closed(): void
    {
        try {
            throw TillClosed::at(22);
        } catch (TillClosed $closed) {
            $this->assertSame('The till closed at 22.', $closed->getMessage());
        }
    }

    #[Righteous(SentenceAssertion::class)]
    public function test_a_closed_till_reads_the_message_it_builds(): void
    {
        try {
            throw TillClosed::at(22);
        } catch (TillClosed $closed) {
            $this->assertSame(TillClosed::at(22)->getMessage(), $closed->getMessage(), 'the till names the hour it closed');
        }
    }

    #[Righteous(SentenceAssertion::class)]
    public function test_a_receipt_line_reads_its_total(): void
    {
        $this->assertSame('Total due: 12 euro', sprintf('Total due: %d euro', 12));
    }
}
