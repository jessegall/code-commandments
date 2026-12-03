<?php

namespace Symfony\Component\HttpFoundation;

class JsonResponse extends Response
{
    public function __construct(mixed $data = null, int $status = 200, array $headers = [], bool $json = false) {}
}
