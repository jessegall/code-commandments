<?php

namespace Shop\Outbound;

use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The health of the counter scale, asked over the network.
 */
final class ScaleHealth
{
    #[Sinful(HandBuiltRequest::class)]
    public function answer(string $host): string
    {
        $socket = fsockopen($host, 8080);
        fputs($socket, "GET /health HTTP/1.0\r\n\r\n");
        $reply = (string) stream_get_contents($socket);
        fclose($socket);

        return trim($reply);
    }
}
