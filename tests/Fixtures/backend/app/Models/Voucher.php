<?php

namespace Shop\Models;

use Illuminate\Database\Eloquent\Model;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Dto;

/**
 * A voucher a customer redeems at checkout, its terms kept in a JSON column.
 */
class Voucher extends Model
{
    protected function casts(): array
    {
        return [
            'terms' => VoucherTerms::class,
            'expires_at' => 'datetime',
        ];
    }
}

/**
 * The terms a voucher is redeemed under, stored with the voucher and read back.
 */
#[Sinful(LeavingDto::class)]
final class VoucherTerms extends Dto
{
    /**
     * @param  list<string>  $categories
     */
    public function __construct(
        public readonly int $minimumSpendCents,
        public readonly array $categories,
    ) {}

    public function covers(string $category, int $spendCents): bool
    {
        return in_array($category, $this->categories, true) && $spendCents >= $this->minimumSpendCents;
    }
}
