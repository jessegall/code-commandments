package backend_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/engine/php"
	_ "github.com/jessegall/code-commandments/engine/php/laravel"
)

func TestTheReportedCasesAreFoundOnlyWhereTheSinIs(t *testing.T) {
	for _, c := range []struct{ sin, says, source string }{
		{"divergent-twin", "one chain that each reader asks for its own", `
final class Found { public function make(): array { return []; } }
final class Extensions { public function implementing(string $contract): Found { return new Found(); } }
final class Journal { public function extensions(): Extensions { return new Extensions(); } }
interface FileSource { public function files(string $id): array; }
interface OfferSource { public function offers(string $id): array; }

final class FileGatherer
{
    public function __construct(private readonly Journal $journal) {}

    public function filesOf(string $id): array
    {
        $files = [];

        foreach ($this->journal->extensions()->implementing(FileSource::class)->make() as $source) {
            array_push($files, ...$source->files($id));
        }

        return array_unique($files);
    }
}

final class OfferReader
{
    public function __construct(private readonly Journal $journal) {}

    public function offersOn(string $id): array
    {
        $offers = [];

        foreach ($this->journal->extensions()->implementing(OfferSource::class)->make() as $source) {
            array_push($offers, ...$source->offers($id));
        }

        return $offers;
    }
}`},
		{"divergent-twin", "one object of a library, set up twice", `
final class Prices
{
    public function configure(\NumberFormatter $format): void
    {
        $format->setAttribute(1, 2);
        $format->setSymbol(1, ',');
        $format->setPattern('#');
        $format->setTextAttribute(1, 'x');
    }
}

final class Weights
{
    public function prepare(\NumberFormatter $format): void
    {
        $format->setAttribute(1, 3);
        $format->setSymbol(1, '.');
        $format->setPattern('0');
        $format->setTextAttribute(1, 'y');
        $format->getLocale();
    }
}`},
		{"divergent-twin", "two copies in plain functions of which one forgets a check", `
final class Feed
{
    public function rows(string $path): array // <-
    {
        $handle = fopen($path, 'r');

        if (! is_resource($handle)) {
            return [];
        }

        $rows = [];

        while (($row = fgetcsv($handle)) !== false) {
            $rows[] = rtrim((string) $row[0]);
        }

        fclose($handle);

        return $rows;
    }
}

final class Roster
{
    public function lines(string $path): array // <-
    {
        $handle = fopen($path, 'r');
        $rows = [];

        while (($row = fgetcsv($handle)) !== false) {
            $rows[] = rtrim((string) $row[0]);
        }

        fclose($handle);

        return $rows;
    }
}`},
		{"divergent-twin", "two handlers of which one forgets a step", `
final class Order { public function lock(): void {} public function markCancelled(): void {} }
final class Stock { public function release(Order $order): void {} }
final class Refunds { public function issue(Order $order): void {} }
final class Mail { public function sendCancellation(Order $order): void {} }

final class CancelByCustomer
{
    public function __construct(private readonly Stock $stock, private readonly Refunds $refunds, private readonly Mail $mail) {}

    public function cancel(Order $order): void // <-
    {
        $order->lock();
        $order->markCancelled();
        $this->stock->release($order);
        $this->refunds->issue($order);
        $this->mail->sendCancellation($order);
    }
}

final class CancelByAdmin
{
    public function __construct(private readonly Refunds $refunds, private readonly Mail $mail) {}

    public function end(Order $order): void // <-
    {
        $order->lock();
        $order->markCancelled();
        $this->refunds->issue($order);
        $this->mail->sendCancellation($order);
    }
}`},
		{"undeclared-member", "a type test held in a local", `
interface Receiver {}
interface EventReceiver extends Receiver { public function onEvent(object $event): void; }

final class Walk
{
    public function give(Receiver $receiver, object $input, bool $isLate): void
    {
        $isForAny = $input instanceof \Countable && $receiver instanceof EventReceiver;

        if ($isForAny) {
            $receiver->onEvent($input);
        }

        if (! $isForAny) {
            $receiver->onEvent($input); // <-
        }

        if ($isLate) {
            $receiver->onEvent($input); // <-
        }
    }
}`},
		{"undeclared-member", "a guard that refuses every other type", `
interface Command {}
final class Rename implements Command { public string $orderId = ''; }
final class Remove implements Command { public string $orderId = ''; }

final class Desk
{
    public function idOf(Command $command): string
    {
        if (! $command instanceof Rename && ! $command instanceof Remove) {
            throw new \LogicException('Expected a command on an order.');
        }

        return $command->orderId;
    }

    public function firstId(Command $command, bool $isOpen): string
    {
        if (! $command instanceof Rename && ! $isOpen) {
            throw new \LogicException('Expected a command on an order.');
        }

        return $command->orderId; // <-
    }
}`},
		{"undeclared-member", "an arm that names several types", `
interface OrderEvent {}
final class Placed implements OrderEvent { public string $orderId = ''; }
final class Paid implements OrderEvent { public string $orderId = ''; }

final class Listener
{
    public function idOf(OrderEvent $event, bool $isKnown): string
    {
        return match (true) {
            $event instanceof Placed, $event instanceof Paid => $event->orderId,
            $isKnown, $event === null => $event->orderId, // <-
            default => '',
        };
    }
}`},
		{"constant-argument", "the class the call runs on, another one in each subclass", `
final class Refused extends \LogicException
{
    public static function for(string $child): self { return new self("{$child} is refused."); }
}

abstract class Child
{
    public static function all(): never { throw Refused::for(static::class); }
    public static function find(): never { throw Refused::for(static::class); }
    public static function first(): never { throw Refused::for(static::class); }
}`},
		{"constant-argument", "the class of the object given, another one each time", `
final class Names
{
    public static function of(string $class): string { return trim($class, '\\'); }

    public static function first(object $given): string { return self::of($given::class); }
    public static function second(object $given): string { return self::of($given::class); }
    public static function third(object $given): string { return self::of($given::class); }
}`},
		{"constant-argument", "one class named by every caller", `
final class Labels
{
    public static function of(
        string $class, // <-
    ): string { return trim($class, '\\'); }

    public static function first(): string { return self::of(Labels::class); }
    public static function second(): string { return self::of(Labels::class); }
    public static function third(): string { return self::of(Labels::class); }
}`},
		{"ternary-work", "a text looked up by a fixed key", `
final class Titles
{
    public function title(bool $isNew): string
    {
        return $isNew ? __('orders.new') : trans('orders.known');
    }

    public function count(bool $isNew, int $count): string
    {
        return $isNew ? __('orders.new') : __('orders.known', ['count' => number_format($count)]); // <-
    }

    public function named(bool $isNew, string $key): string
    {
        return $isNew ? __('orders.new') : __($key);
    }

    public function joined(bool $isNew): string
    {
        return $isNew ? __('orders.new') : implode(', ', ['a', 'b']); // <-
    }
}`},
		{"converted-argument", "a wrapper where a caller leaves the value out", `
interface Option {}
final readonly class Some implements Option { public function __construct(public string $value) {} }
final readonly class None implements Option {}

final class Tasks
{
    public function handTo(string $holder, Option $actor = new None()): void {}
}

final class Desk
{
    public function __construct(private Tasks $tasks) {}

    public function first(string $actor): void { $this->tasks->handTo('a', new Some($actor)); }
    public function second(string $actor): void { $this->tasks->handTo('b', new Some($actor)); }
    public function nobody(): void { $this->tasks->handTo('c'); }
}`},
		{"converted-argument", "a wrapper every caller writes", `
interface Option {}
final readonly class Some implements Option { public function __construct(public string $value) {} }
final readonly class None implements Option {}

final class Tasks
{
    public function handTo(string $holder, Option $actor = new None()): void {}
}

final class Desk
{
    public function __construct(private Tasks $tasks) {}

    public function first(string $actor): void { $this->tasks->handTo('a', new Some($actor)); } // <-
    public function second(string $actor): void { $this->tasks->handTo('b', new Some($actor)); } // <-
}`},
		{"all-optional-data", "a page object whose layout its parent always sends", `
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Optional;

abstract class ListPage extends Data { public string $title; }

final class RuleShowPage extends ListPage
{
    public string|Optional $target;
}

final class Grid extends Data // <-
{
    public int|Optional $columns;
}`},
		{"unread-collaborator", "a collaborator read by a trait of the trait the class uses", `
final class Rules { public function all(): array { return []; } }

trait ReadsRules { private function rules(): array { return $this->startupRules->all(); } }
trait FindsPairs { use ReadsRules; public function pairs(): array { return $this->rules(); } }

final class ReadHandler
{
    use FindsPairs;

    public function __construct(private Rules $startupRules) {}
}

final class ListHandler
{
    use FindsPairs;

    public function __construct(
        private Rules $startupRules,
        private Rules $spareRules, // <-
    ) {}
}`},
		{"undeclared-member", "a member a used trait declares", `
final class TaskInHand { public string $id = ''; }

/** @template TItem of object */
trait HoldsItems
{
    /** @return TItem */
    public function focused(): object { return $this->items[0]; }
}

final class TasksInHand
{
    /** @use HoldsItems<TaskInHand> */
    use HoldsItems;

    public function __construct(private array $items) {}
}

final class State
{
    public function idOf(TasksInHand $tasks): string { return $tasks->focused()->id; }
    public function nameOf(TasksInHand $tasks): string { return $tasks->nameless(); } // <-
}`},
		{"config-read", "a settings class whose key the case of an enum names", `
use Illuminate\Contracts\Config\Repository;

enum Folder: string
{
    case Uploads = 'uploads';

    public function setting(): string { return "folders.{$this->value}"; }
}

final readonly class FolderSettings
{
    public function __construct(private Repository $config) {}

    public function pathOf(Folder $folder): string { return $this->config->string($folder->setting()); }
}

final readonly class Uploads
{
    public function __construct(private Repository $config) {}

    public function pathOf(string $name): string
    {
        return $this->config->string('folders.uploads') . trim($name); // <-
    }
}`},
		{"query-in-loop", "a loop that turns at most once", `
use Illuminate\Database\Eloquent\Model;
abstract class Option extends \PhpOption\Option {}

final class User extends Model {}

final class Desk
{
    /** @param list<string> $ids */
    public function each(Option $chosen, array $ids): array
    {
        $found = [];

        foreach ($chosen as $id) {
            $found[] = User::query()->findOrFail($id);
        }

        foreach ($ids as $id) {
            $found[] = User::query()->findOrFail($id); // <-
        }

        return $found;
    }

    /** @param list<string> $ids */
    public function first(array $ids): ?User
    {
        foreach ($ids as $id) {
            return User::query()->findOrFail($id);
        }

        return null;
    }

    /** @param list<string> $ids */
    public function firstNamed(array $ids): ?User
    {
        foreach ($ids as $id) {
            if ($id === '') {
                continue;
            }

            return User::query()->findOrFail($id); // <-
        }

        return null;
    }
}`},
		{"unused-parameter", "what the gate hands every ability of a policy", `
use Illuminate\Database\Eloquent\Model;
use Illuminate\Support\Facades\Gate;

final class User extends Model {}
final class Invoice extends Model {}
final class Stock {}

final class InvoicePolicy
{
    public function update(User $user, Invoice $invoice, string $reason): bool { return $reason !== ''; }

    private function isOpen(User $user, Invoice $invoice): bool { return $invoice->isOpen; } // <-
}

final class StockPolicy
{
    public function update(User $user, string $reason): bool { return $reason !== ''; } // <-
}

final class Boot
{
    public function register(): void { Gate::policy(Invoice::class, InvoicePolicy::class); }
}`},
		{"manual-input-cast", "an optional value the caller decides on", `
use Spatie\LaravelData\Data;

abstract class Option extends \PhpOption\Option {}

final readonly class Weight { public static function of(int $grams): self { return new self(); } }

final class RowData extends Data
{
    public function __construct(
        public readonly Option $cancelHref,
        public readonly Weight $weight, // <-
    ) {}
}

final class Rows
{
    public function first(bool $mayCancel, int $grams): RowData
    {
        return RowData::from(['cancelHref' => Option::when($mayCancel, '/cancel'), 'weight' => Weight::of($grams)]);
    }

    public function second(bool $mayCancel, int $grams): RowData
    {
        return RowData::from(['cancelHref' => Option::when($mayCancel, '/other'), 'weight' => Weight::of($grams)]);
    }
}`},
		{"unused-private-member", "a private method another object of the class is handed as a callable", `
final class Limit
{
    public function __construct(private int $at) {}

    /** @return list<self> */
    public static function newestOf(self ...$limits): array
    {
        $newest = [];

        foreach ($limits as $limit) {
            if (array_filter($newest, $limit->isReportedBefore(...)) === []) {
                $newest[] = $limit;
            }
        }

        return $newest;
    }

    private function isReportedBefore(self $other): bool { return $other->at < $this->at; }

    private function isReportedAfter(self $other): bool { return $other->at > $this->at; } // <-
}`},
		{"undeclared-member", "a value whose own type a template names", `
interface Record {}
final class Project implements Record { public function __construct(public string $title) {} }

/** @template TRecord of Record */
interface Records
{
    /** @return TRecord */
    public function find(string $id): Record;

    /** @return Record the first one */
    public function first(): Record;
}

final class Page
{
    public function titleOf(Records $projects, string $id): string
    {
        $project = $projects->find($id);

        return $project->title . $projects->find($id)->title;
    }

    public function firstTitle(Records $projects): string
    {
        return $projects->first()->title; // <-
    }
}`},
		{"repeated-record-shape", "a local of the same name is not the same value", `
final class SettingData
{
    public static function from(array $values): self { return new self(); }
}

final class NoticeData
{
    public static function from(array $values): self { return new self(); }
}

final class Settings
{
    public function priority(array $all): SettingData
    {
        $choices = array_filter($all);

        return SettingData::from(['title' => 'Priority', 'choices' => $choices, 'mark' => 1]);
    }

    public function complexity(array $all): SettingData
    {
        $choices = array_reverse($all);

        return SettingData::from(['title' => 'Complexity', 'choices' => $choices, 'mark' => 2]);
    }

    public function noChats(string $title): NoticeData
    {
        return NoticeData::from(['title' => $title, 'icon' => 'speech', 'text' => 'No chats']); // <-
    }

    public function noComments(string $title): NoticeData
    {
        return NoticeData::from(['title' => $title, 'icon' => 'speech', 'text' => 'No comments']); // <-
    }
}`},
		{"repeated-record-shape", "a member of a type is the same value in every place", `
final class ReplyData
{
    public static function from(array $values): self { return new self(); }
}

final class Call
{
    public function __construct(public readonly string $token) {}
}

final class Replies
{
    public function refused(Call $call, string $why): ReplyData
    {
        return ReplyData::from(['token' => $call->token, 'status' => 'refused', 'value' => $why]); // <-
    }

    public function printed(Call $call, string $label): ReplyData
    {
        $value = strtoupper($label);

        return ReplyData::from(['token' => $call->token, 'status' => 'printed', 'value' => $value]); // <-
    }
}`},
		{"lone-implementation-named-otherwise", "an interface with more than one implementer", `
interface Actor { public function key(): string; }
interface Clock { public function now(): int; }

abstract class Model {}

final class KeyedActor implements Actor { public function key(): string { return 'keyed'; } }
final class User extends Model implements Actor { public function key(): string { return 'user'; } }
final class Agent extends Model implements Actor { public function key(): string { return 'agent'; } }

final class FrozenWatch implements Clock { public function now(): int { return 1; } } // <-

final class Report { public function __construct(private Actor $actor, private Clock $clock) {} }`},
		{"query-in-loop", "a loop over an option a model documents", `
use Illuminate\Database\Eloquent\Model;

/** @template T @extends \PhpOption\Option<T> */
abstract class Option extends \PhpOption\Option {}
final class Approval extends Model {}

/**
 * @property Option<string> $approval_id
 * @property array<int, string> $reader_ids
 */
final class Plan extends Model {}

final class ApprovalReader
{
    public function of(Plan $plan): ?Approval
    {
        foreach ($plan->approval_id as $id) {
            return Approval::query()->find($id);
        }

        return null;
    }

    public function all(Plan $plan): array
    {
        $found = [];

        foreach ($plan->reader_ids as $id) {
            $found[] = Approval::query()->find($id); // <-
        }

        return $found;
    }
}`},
		{"train-wreck", "an option around the answer is no neighbour", `
abstract class Option extends \PhpOption\Option {}
final class Notice { public function words(): string { return ''; } }
final class Access { public function refusal(): Option { return $this->refusal; } public function notice(): Notice { return new Notice(); } }
final class AccessReader { public function of(string $id): Access { return new Access(); } }

final class StartLock
{
    public function __construct(private readonly AccessReader $access) {}

    public function reason(string $id): Option
    {
        return $this->access->of($id)->refusal()->map(static fn (): string => 'locked');
    }

    public function words(string $id): string
    {
        return $this->access->of($id)->notice()->words(); // <-
    }
}`},
		{"param-resolved-from-param", "an answer about an id, no thing kept under it", `
/** @template T @extends \PhpOption\Option<T> */
abstract class Maybe extends \PhpOption\Option {}
final class Desk { public function name(): string { return 'desk'; } }
final class Desks
{
    /** @return Maybe<string> */
    public function refusalOf(string $id): Maybe { return $this->refusals[$id]; }
    public function byId(string $id): Desk { return $this->desks[$id]; }
}
final class DeskReader
{
    /** @return Maybe<string> */
    private static function refusal(Desks $desks, string $id): Maybe { return $desks->refusalOf($id); }

    private static function nameOf(Desks $desks, string $id): string // <-
    {
        return $desks->byId($id)->name();
    }
}`},
		{"single-key-spread", "a method that fills two keys, each under a condition", `
final class ShelfChange
{
    public function __construct(private readonly array $given) {}

    public function both(): array { return ['id' => 1, ...$this->filled()]; }

    public function one(): array { return ['id' => 1, ...$this->named()]; } // <-

    private function filled(): array
    {
        $filled = [];

        if (isset($this->given['name'])) {
            $filled['name'] = $this->given['name'];
        }

        if (isset($this->given['place'])) {
            $filled['place'] = $this->given['place'];
        }

        return $filled;
    }

    private function named(): array
    {
        $filled = [];
        $filled['name'] = $this->given['name'];

        return $filled;
    }
}`},
		{"query-in-loop", "a relation that is already loaded", `
use Illuminate\Database\Eloquent\Model;

final class Crate extends Model
{
    public function labels() { return $this->hasMany(Crate::class); }
}

final class CrateReader
{
    public function filled(Crate $crate, array $relations): int
    {
        $count = 0;

        foreach ($relations as $relation) {
            $count += $crate->getRelation($relation)->first() === null ? 0 : 1;
        }

        return $count;
    }

    public function named(Crate $crate, array $names): array
    {
        $found = [];

        foreach ($names as $name) {
            $found[] = $crate->where('name', $name)->first(); // <-
        }

        return $found;
    }
}`},
		{"repeated-record-shape", "records of the same length and values under other keys", `
final class Reply
{
    private function __construct(public readonly array $said) {}

    public static function of(array $said): self { return new self($said); }
}

final class Replies
{
    public function closed(string $token): Reply { return Reply::of(['status' => 'closed', 'value' => null, 'token' => $token]); } // <-

    public function shut(int $token): Reply { return Reply::of(['status' => 'closed', 'value' => null, 'token' => $token + 1]); } // <-

    public function sold(string $token): Reply { return Reply::of(['reason' => 'closed', 'buyer' => null, 'price' => $token]); }
}`},
		{"checked-then-read", "a file that may not be there", `
use Illuminate\Filesystem\Filesystem;

final class Labels { public function has(string $key): bool { return true; } public function of(string $key): string { return ''; } }

final class LabelReader
{
    public function __construct(private readonly Filesystem $files, private readonly Labels $labels) {}

    public function written(string $path): string
    {
        if ($this->files->isFile($path)) {
            return $this->files->get($path);
        }

        return '';
    }

    public function kept(string $key): string
    {
        if ($this->labels->has($key)) { // <-
            return $this->labels->of($key);
        }

        return '';
    }
}`},
		{"repeated-named-call", "an option around another value each time", `
abstract class Option extends \PhpOption\Option {}
final class Some extends Option { public function __construct(private readonly mixed $value) {} }
final class Mark { public function __construct(public readonly string $text) {} }
final class Post
{
    public function send(string $to, mixed ...$extra): void {}
}
final class Sender
{
    public function __construct(private readonly Post $post) {}

    public function first(string $key): void { $this->post->send('a', copy: new Some($key)); }

    public function second(string $words): void { $this->post->send('b', copy: new Some($words.'!')); }

    public function third(): void { $this->post->send('a', mark: new Mark('x')); } // <-

    public function fourth(): void { $this->post->send('b', mark: new Mark('x')); } // <-
}`},
		{"feature-envy", "an option whose value is weighed with more of the same object", `
abstract class Option extends \PhpOption\Option {}
final class Offer
{
    public function __construct(public readonly Option $dialog, public readonly Option $address, public readonly string $method, public readonly string $name) {}
}
final class OfferGate
{
    public function allows(Offer $offer): bool // <-
    {
        foreach ($offer->dialog as $dialog) {
            return $this->opens($dialog);
        }

        foreach ($offer->address->filter(static fn (): bool => $offer->method !== 'get') as $address) {
            return $this->opens($address);
        }

        return true;
    }

    public function linesOf(Offer $offer): array // <-
    {
        $lines = [];

        foreach ($offer->dialog as $dialog) {
            if ($dialog !== $offer->method) {
                $lines[] = $offer->name.' '.$dialog;
            }
        }

        return $lines;
    }

    public function dialogOf(Offer $offer): string
    {
        foreach ($offer->dialog as $dialog) {
            if ($dialog !== 'none') {
                return 'dialog '.$dialog;
            }
        }

        return '';
    }

    public function addressOf(Offer $offer, array $known): Option
    {
        return $offer->address
            ->flatMap(static fn (string $address): Option => $known[$address])
            ->map(static fn (string $address): bool => $address !== 'none');
    }

    public function knownOf(Option $address, array $known): Option
    {
        return $address
            ->flatMap(static fn (string $name): Option => $known[$name])
            ->map(static fn (string $name): bool => $name !== 'none');
    }

    private function opens(string $dialog): bool { return $dialog !== ''; }
}`},
		{"unnamed-vocabulary-literal", "the value an empty option falls back on", `
class Option extends \PhpOption\Option { public function getOrElse($default) { return $default; } }
final class Words { public const string NONE = ''; }
final class Label { public function print(string $size): void {} }
final class Sizes { public const string SMALL = 'small'; }
final class LabelText
{
    public function first(Option $text): string { return $text->getOrElse(Words::NONE); }

    public function large(Label $label): void { $label->print(Sizes::SMALL); }
}
final class LabelLine
{
    public function second(Option $text): string { return $text->getOrElse(''); }

    public function small(Label $label): void { $label->print('small'); } // <-
}`},
	} {
		t.Run(c.sin+" "+c.says, func(t *testing.T) {
			root, source := t.TempDir(), "<?php\n\nnamespace Shop;\n"+c.source+"\n"
			for name, text := range map[string]string{"composer.lock": `{"packages": [{"name": "laravel/framework", "version": "v13.0.0"}, {"name": "spatie/laravel-data", "version": "4.18.0"}, {"name": "phpoption/phpoption", "version": "1.9.4"}]}`, "Shop.php": source} {
				if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			codebase, err := php.Here().Scan(root)
			if err != nil {
				t.Fatal(err)
			}
			var found, wanted []string
			for _, match := range shipped(t, c.sin).Find(codebase) {
				found = append(found, fmt.Sprint(match.Line()))
			}
			for at, line := range strings.Split(source, "\n") {
				if strings.Contains(line, "// <-") {
					wanted = append(wanted, fmt.Sprint(at+1))
				}
			}
			slices.Sort(found)
			if slices.Sort(wanted); !slices.Equal(found, wanted) {
				t.Errorf("found on lines %v, want %v", found, wanted)
			}
		})
	}
}
