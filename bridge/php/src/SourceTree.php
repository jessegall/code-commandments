<?php

declare(strict_types=1);

namespace CodeCommandments\PhpBridge;

use PhpParser\ErrorHandler\Collecting;
use PhpParser\Node;
use PhpParser\Token;

/**
 * One file's tree as the bridge reads it: the code it was parsed from, its statements, the errors met reading it, and
 * its tokens.
 */
final readonly class SourceTree
{
    /**
     * @param  list<Node>  $statements
     * @param  list<Token>  $tokens
     */
    public function __construct(
        public string $code,
        public array $statements,
        public Collecting $errors,
        public array $tokens,
    ) {}
}
