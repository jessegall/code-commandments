import { expect, it, vi } from 'vitest';

type Toast = { title: string; until: number | null };

const raised: Toast[] = [];

function restore(pending: Toast[], now: number): void {
    for (const toast of pending) {
        if (toast.until !== null && toast.until > now) raised.push(toast);
    }
}

it('raises no toast for an operation whose window has closed', async () => {
    setTimeout(() => restore([{ title: 'deleted', until: 5 }], 10), 0);
    await new Promise((resolve) => setTimeout(resolve, 20));
    // @sin AbsenceAfterFixedWait
    expect(raised).toHaveLength(0);
});

// @fixed AbsenceAfterFixedWait
it('raises a toast only for the operation still inside its window', async () => {
    setTimeout(() => restore([{ title: 'deleted', until: 5 }, { title: 'archived', until: 20 }], 10), 0);
    await vi.waitFor(() => expect(raised).toHaveLength(1));
    expect(raised[0]).toEqual({ title: 'archived', until: 20 });
});
