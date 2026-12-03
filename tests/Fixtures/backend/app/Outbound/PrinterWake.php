<?php

namespace Shop\Outbound;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The label printer on the shop floor, woken over its own socket before a print run.
 */
final class PrinterWake
{
    #[Sinful(HandBuiltRequest::class)]
    public function wake(string $socket, string $tray): void
    {
        $connection = stream_socket_client("unix://{$socket}");
        if ($connection !== false) {
            fwrite($connection, "POST /trays/{$tray}/wake HTTP/1.1\r\nHost: printer\r\n\r\n");
        }
    }

    #[Righteous(HandBuiltRequest::class)]
    public function reachable(string $host, int $port): bool
    {
        $probe = @fsockopen($host, $port, timeout: 1);
        if ($probe === false) {
            return false;
        }
        fclose($probe);

        return true;
    }
}
