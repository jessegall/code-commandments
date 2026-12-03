<?php

namespace Shop\Planning;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The phase a planner reads by its number.
 */
final class PhaseReader
{
    public function phaseAt(int $number): string
    {
        return sprintf('phase %d', $number);
    }
}

/**
 * The tasks of a plan, counted by the plan's number.
 */
final class PlanTaskCounter
{
    public function countIn(int $plan): int
    {
        return $plan * 3;
    }
}

/**
 * The board a planner opens: the phase and the plan asked for, each only when the request names one.
 */
final class PlanningBoard
{
    public function __construct(
        private readonly ?int $phaseNumber,
        private readonly ?int $planNumber,
        private readonly PhaseReader $phases,
        private readonly PlanTaskCounter $tasks,
        private readonly array $filters,
    ) {}

    #[Righteous(NearDuplicateFunction::class)]
    public function phase(): ?string
    {
        if ($this->phaseNumber === null) {
            return null;
        }

        return $this->phases->phaseAt($this->phaseNumber);
    }

    #[Righteous(NearDuplicateFunction::class)]
    public function taskCount(): ?int
    {
        if ($this->planNumber === null) {
            return null;
        }

        return $this->tasks->countIn($this->planNumber);
    }

    #[Sinful(NearDuplicateFunction::class)]
    public function ownerFilter(): ?string
    {
        if (! array_key_exists('owner', $this->filters)) {
            return null;
        }

        return trim((string) $this->filters['owner']);
    }

    #[Sinful(NearDuplicateFunction::class)]
    public function labelFilter(): ?string
    {
        if (! array_key_exists('label', $this->filters)) {
            return null;
        }

        return trim((string) $this->filters['label']);
    }
}
