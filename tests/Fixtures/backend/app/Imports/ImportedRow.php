<?php

namespace Shop\Imports;

use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Dto;

/**
 * One row of a supplier's spreadsheet, as the importer reads it.
 */
final class ImportedRow extends Dto
{
    /**
     * @param  array<string, string>  $cells
     */
    public function __construct(
        public readonly int $line,
        #[Sinful(MutableDtoProperty::class)]
        public array $cells,
        public ?string $error = null,
    ) {}

    /**
     * @param  list<string>  $headers
     * @param  list<string>  $values
     */
    public static function fromCsv(int $line, array $headers, array $values): self
    {
        if (count($headers) !== count($values)) {
            return new self($line, [], "line {$line} has ".count($values).' cells for '.count($headers).' headers');
        }

        return new self($line, array_combine($headers, $values));
    }

    /**
     * @return list<string>
     */
    public function blankColumns(): array
    {
        $blank = [];
        foreach ($this->cells as $column => $value) {
            if (trim($value) === '') {
                $blank[] = $column;
            }
        }

        return $blank;
    }
}
