<?php

declare(strict_types=1);

namespace CodeCommandments\PhpBridge;

use FilesystemIterator;
use PhpParser\Error;
use PhpParser\ErrorHandler\Collecting;
use PhpParser\Lexer;
use PhpParser\Node;
use PhpParser\Parser\Php8;
use PhpParser\PhpVersion;
use RecursiveDirectoryIterator;
use RecursiveIteratorIterator;

/**
 * The one place the bridge parses a PHP file: each raw tree, before any visitor, is kept on disk by its content and the
 * parser's own files (never the bridge around it), so both passes of a run and every later run, whatever the release,
 * read the tree made once. A content this process already parsed throws ParsedTwice; a run given no folder keeps its
 * trees in a passing one of the system's.
 */
final class ParsedTrees
{
    private const int FORMAT = 2;

    /**
     * The content digests this process parsed.
     *
     * @var array<string, true>
     */
    private array $parsed = [];

    /**
     * The trees whose file could not be written, held so they are still parsed once.
     *
     * @var array<string, array{list<Node>, list<Error>}>
     */
    private array $unwritten = [];

    private readonly Lexer $lexer;

    private readonly Php8 $parser;

    private readonly string $folder;

    public function __construct(string $folder)
    {
        $version = PhpVersion::getNewestSupported();
        $this->lexer = $version->isHostVersion() ? new Lexer() : new Lexer\Emulative($version);
        $this->parser = new Php8($this->lexer, $version);
        $this->folder = $folder.'/'.self::parserIdentity().'-'.self::FORMAT;
    }

    public static function passing(): self
    {
        $folder = sys_get_temp_dir().'/code-commandments-php-trees-'.getmypid().'-'.bin2hex(random_bytes(4));
        $trees = new self($folder);
        register_shutdown_function(static fn () => self::remove($folder));

        return $trees;
    }

    public function of(string $path, string $code): SourceTree
    {
        [$statements, $parsing] = $this->raw($path, $code);
        $errors = new Collecting();
        foreach ($parsing as $error) {
            $errors->handleError($error);
        }

        return new SourceTree($code, $statements, $errors, $this->lexer->tokenize($code, new Collecting()));
    }

    /**
     * @return array{list<Node>, list<Error>}
     */
    private function raw(string $path, string $code): array
    {
        $digest = hash('xxh128', $code);
        $file = "{$this->folder}/".substr($digest, 0, 2)."/{$digest}.tree";
        $held = $this->unwritten[$digest] ?? null;
        if ($held !== null) {
            return $held;
        }
        $kept = @file_get_contents($file);
        $tree = $kept === false ? false : @unserialize($kept);
        if (is_array($tree) && count($tree) === 2) {
            @touch($file);

            return [$tree[0], array_map(static fn (array $error) => new Error($error[0], $error[1]), $tree[1])];
        }
        if (isset($this->parsed[$digest])) {
            throw ParsedTwice::for($path);
        }
        $this->parsed[$digest] = true;
        $errors = new Collecting();
        $tree = [array_values($this->parser->parse($code, $errors) ?? []), $errors->getErrors()];
        if (! $this->write($file, [$tree[0], array_map(static fn (Error $error) => [$error->getRawMessage(), $error->getAttributes()], $tree[1])])) {
            $this->unwritten[$digest] = $tree;
        }

        return $tree;
    }

    /**
     * @param  array{list<Node>, list<array{string, array<string, mixed>}>}  $tree
     */
    private function write(string $file, array $tree): bool
    {
        if (! is_dir(dirname($file)) && ! @mkdir(dirname($file), 0o777, true) && ! is_dir(dirname($file))) {
            return false;
        }
        $temporary = $file.'.'.getmypid().'.'.bin2hex(random_bytes(4));

        return @file_put_contents($temporary, serialize($tree)) !== false && @rename($temporary, $file);
    }

    private static function parserIdentity(): string
    {
        $files = [];
        foreach (new RecursiveIteratorIterator(new RecursiveDirectoryIterator(__DIR__.'/../parser', FilesystemIterator::SKIP_DOTS)) as $file) {
            $files[] = $file->getPathname();
        }
        sort($files);
        $hash = hash_init('xxh128');
        foreach ($files as $file) {
            hash_update_file($hash, $file);
        }

        return substr(hash_final($hash), 0, 16);
    }

    private static function remove(string $folder): void
    {
        if (! is_dir($folder)) {
            return;
        }
        $entries = new RecursiveIteratorIterator(new RecursiveDirectoryIterator($folder, FilesystemIterator::SKIP_DOTS), RecursiveIteratorIterator::CHILD_FIRST);
        foreach ($entries as $entry) {
            if ($entry->isDir()) {
                @rmdir($entry->getPathname());

                continue;
            }
            @unlink($entry->getPathname());
        }
        @rmdir($folder);
    }
}
