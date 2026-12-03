<?php

namespace Shop\Search;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Dto;

/**
 * The filters a shopper typed into the search box, read from the request and never sent back.
 */
#[Sinful(DtoNamedData::class)]
final readonly class SearchFilterData extends Dto
{
    /**
     * @param  list<string>  $brands
     */
    public function __construct(
        public string $query,
        public array $brands,
        public ?int $maxPriceCents,
    ) {}

    /**
     * @return list<string>
     */
    public function terms(): array
    {
        return array_values(array_filter(explode(' ', mb_strtolower($this->query))));
    }
}

/**
 * The FIX for {@see SearchFilterData}: named for what it holds.
 */
#[Fixed(DtoNamedData::class)]
final readonly class SearchFilter extends Dto
{
    public function __construct(public string $query) {}
}
