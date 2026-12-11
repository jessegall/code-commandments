import { expect, it, vi } from 'vitest';

class BasketSync {
    lastError: string | null = null;
    private readonly sent: string[] = [];

    push(line: string): void {
        queueMicrotask(() => this.sent.push(line));
    }

    sentLines(): string[] {
        return this.sent;
    }
}

it('leaves no error behind after an empty basket syncs', async () => {
    const sync = new BasketSync();
    await new Promise<void>((done) => {
        setTimeout(done, 10);
    });
    // @sin AbsenceAfterFixedWait
    expect(sync.lastError).toBeNull();
});

it('sends the line and leaves no error behind', async () => {
    const sync = new BasketSync();
    sync.push('watch-1');
    await new Promise<void>((done) => {
        setTimeout(done, 10);
    });
    expect(sync.sentLines()).toEqual(['watch-1']);
    // @righteous AbsenceAfterFixedWait
    expect(sync.lastError).toBeNull();
});

it('sends a line and only then checks that no error is left', async () => {
    const sync = new BasketSync();
    sync.push('watch-2');
    await new Promise<void>((done) => {
        setTimeout(done, 10);
    });
    expect(sync.sentLines()).not.toHaveLength(0);
    // @righteous AbsenceAfterFixedWait
    expect(sync.lastError).toBeNull();
});

it('starts a sync timer without waiting on it', () => {
    const sync = new BasketSync();
    setTimeout(() => sync.push('watch-3'), 0);
    // @righteous AbsenceAfterFixedWait
    expect(sync.lastError).toBeNull();
});
