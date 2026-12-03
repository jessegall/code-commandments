<?php

namespace Shop\Outbound;

use Illuminate\Http\Client\PendingRequest;
use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The stock a marketplace shows for each product, kept equal to the shop's.
 */
final class StockMirror
{
    public function __construct(private readonly PendingRequest $marketplace) {}

    #[Sinful(SharedRequestMethod::class)]
    public function replace(string $sku, int $count): int
    {
        $this->marketplace->delete("stock/{$sku}")->throw();
        $created = $this->marketplace->post('stock', ['sku' => $sku, 'count' => max(0, $count)])->throw();

        return $created->status();
    }

    #[Fixed(SharedRequestMethod::class)]
    public function replaced(string $sku, int $count): int
    {
        $this->withdraw($sku);

        return $this->offer($sku, $count);
    }

    private function withdraw(string $sku): void
    {
        $this->marketplace->delete("stock/{$sku}")->throw();
    }

    private function offer(string $sku, int $count): int
    {
        return $this->marketplace->post('stock', ['sku' => $sku, 'count' => max(0, $count)])->throw()->status();
    }
}
