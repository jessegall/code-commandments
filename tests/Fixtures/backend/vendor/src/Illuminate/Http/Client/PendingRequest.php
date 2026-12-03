<?php

namespace Illuminate\Http\Client;

class PendingRequest
{
    /** @return $this */
    public function timeout(int|float $seconds) {}
    /** @return $this */
    public function withToken(string $token) {}
    public function get(string $url, array $query = []): Response {}
    public function post(string $url, array $data = []): Response {}
    public function put(string $url, array $data = []): Response {}
    public function delete(string $url, array $data = []): Response {}
}
