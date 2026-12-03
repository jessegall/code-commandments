<?php

namespace Shop\Payments;

use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Dto;

/**
 * What the payment gateway answered to a charge, read once and turned into a payment state.
 */
#[Sinful(DtoNamedData::class)]
final class GatewayReplyData extends Dto
{
    public function __construct(
        public readonly string $reference,
        public readonly string $outcome,
        public readonly ?string $declineCode = null,
    ) {}

    public static function fromHeaders(array $headers): self
    {
        return new self($headers['x-reference'], $headers['x-outcome'], $headers['x-decline'] ?? null);
    }

    public function declined(): bool
    {
        return $this->outcome === 'declined' && $this->declineCode !== null;
    }
}
