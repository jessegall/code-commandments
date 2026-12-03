<?php

namespace Shop\Orchestra;

use Closure;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A rehearsal a conductor runs: the tempo it keeps and the sections it calls on.
 */
final class Rehearsal
{
    private int $tempo = 60;

    /**
     * @var array<string, Section>
     */
    private array $sections = [];

    #[Righteous(ChainSwitch::class)]
    public static function open(): self
    {
        return new self();
    }

    public function tempo(int $beats): static
    {
        $this->tempo = $beats;

        return $this;
    }

    public function seat(string $name): static
    {
        $this->sections[$name] = new Section();

        return $this;
    }

    /**
     * @param  Closure(Section): mixed  $part
     */
    public function rehearse(string $name, Closure $part): static
    {
        $part($this->sections[$name]);

        return $this;
    }

    #[Sinful(FlattenedSubject::class)]
    public function muteSection(string $name): static
    {
        $this->sections[$name]->mute();

        return $this;
    }

    #[Sinful(ChainSwitch::class)]
    public function section(string $name): Section
    {
        return $this->sections[$name]->play($this->tempo);
    }
}
