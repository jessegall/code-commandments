<?php

namespace Shop\Menus;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The card a café prints for the day: its title, its dishes and the size of the paper.
 */
final readonly class MenuCard
{
    /**
     * @param  list<string>  $dishes
     */
    public function __construct(private string $day, private array $dishes) {}

    /**
     * @return array<string, mixed>
     */
    #[Sinful(SingleKeySpread::class)]
    public function printed(): array
    {
        return [
            ...$this->heading(),
            'dishes' => $this->dishes,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    #[Fixed(SingleKeySpread::class)]
    public function shown(): array
    {
        return [
            'heading' => $this->headingText(),
            'dishes' => $this->dishes,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    #[Righteous(SingleKeySpread::class)]
    public function folded(): array
    {
        return [
            ...$this->paper(),
            'dishes' => $this->dishes,
        ];
    }

    /**
     * @return array{heading: string}
     */
    private function heading(): array
    {
        return ['heading' => 'Menu of '.$this->day];
    }

    private function headingText(): string
    {
        return 'Menu of '.$this->day;
    }

    /**
     * @return array{width: int, height: int}
     */
    private function paper(): array
    {
        return ['width' => 148, 'height' => count($this->dishes) > 8 ? 297 : 210];
    }
}
