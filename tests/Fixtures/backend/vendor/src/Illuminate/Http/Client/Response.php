<?php

namespace Illuminate\Http\Client;

class Response
{
    /** @return $this */
    public function throw() {}
    public function json(?string $key = null): mixed {}
    public function status(): int {}
}
