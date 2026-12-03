<?php

namespace Shop\Kiosk;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The receipts a kiosk keeps, each under its number.
 */
final class ReceiptBook
{
    public function __construct(private readonly array $lines) {}

    public function line(int $number, string $till): string
    {
        return sprintf('%s/%d %s', $till, $number, $this->lines[$number] ?? '');
    }
}

/**
 * The desk that prints a kiosk's receipts, for a shopper or for the till.
 */
final class ReceiptDesk
{
    public int $copies = 1;

    public function __construct(private readonly ReceiptBook $book) {}

    #[Sinful(TernaryWork::class)]
    public function printed(int $number, ?string $till): string
    {
        return $till === null ? $this->book->line($number, 'shop') : $this->book->line($number, $till);
    }

    #[Fixed(TernaryWork::class)]
    public function receipt(?int $number): ?string
    {
        return $this->receiptAt($number);
    }

    #[Righteous(TernaryWork::class)]
    public function copiesOf(?ReceiptDesk $desk): string
    {
        $copies = $desk === null ? 0 : $desk->copies;

        return $copies > 1 ? 'copies' : 'single';
    }

    private function receiptAt(?int $number): ?string
    {
        if ($number === null) {
            return null;
        }

        return $this->book->line($number, 'shop');
    }
}
