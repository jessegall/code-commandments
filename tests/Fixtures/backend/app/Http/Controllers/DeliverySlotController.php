<?php

namespace Shop\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Routing\Controller;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Dto;

/**
 * The delivery slots the checkout offers, sent to the browser as JSON.
 */
#[Sinful(LeavingDto::class)]
final class DeliverySlot extends Dto
{
    public function __construct(
        public readonly string $startsAt,
        public readonly string $endsAt,
        public readonly int $feeCents,
    ) {}

    public static function between(string $startsAt, string $endsAt): self
    {
        $minutes = intdiv(strtotime($endsAt) - strtotime($startsAt), 60);

        return new self($startsAt, $endsAt, $minutes < 120 ? 495 : 0);
    }
}

/**
 * The carrier's answer to a slot query, read once and never sent on.
 */
#[Righteous(LeavingDto::class)]
final class CarrierSlotAnswer extends Dto
{
    public function __construct(
        public readonly int $offered,
        public readonly int $remaining,
    ) {}

    public static function remainingAfter(int $offered, int $taken): int
    {
        return max(0, $offered - $taken);
    }
}

final class DeliverySlotController extends Controller
{
    public function index(): JsonResponse
    {
        return new JsonResponse(array_map(DeliverySlot::between(...), ['09:00', '13:00'], ['12:00', '17:00']));
    }

    public function remaining(int $offered, int $taken): JsonResponse
    {
        return new JsonResponse(['remaining' => CarrierSlotAnswer::remainingAfter($offered, $taken)]);
    }
}
