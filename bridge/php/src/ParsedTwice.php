<?php

declare(strict_types=1);

namespace CodeCommandments\PhpBridge;

use LogicException;

/**
 * A file the bridge set out to parse a second time in one process, which ParsedTrees forbids: its tree was made once.
 */
final class ParsedTwice extends LogicException
{
    public static function for(string $path): self
    {
        return new self("{$path} was parsed twice in one process; its tree is read from ParsedTrees");
    }
}
