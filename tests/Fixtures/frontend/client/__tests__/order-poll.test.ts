import { expect, it, vi } from 'vitest';

it('does not poll an order that is already paid', async () => {
    const poll = vi.fn();
    const status: string = 'paid';
    for (let attempt = 0; attempt < 3; attempt++) {
        if (status !== 'paid') poll();
        await new Promise((resolve) => setTimeout(resolve, 50));
    }
    // @sin AbsenceAfterFixedWait
    expect(poll).not.toHaveBeenCalled();
});

it('polls an open order after the pause', async () => {
    const poll = vi.fn();
    poll();
    await new Promise((resolve) => setTimeout(resolve, 50));
    // @righteous AbsenceAfterFixedWait
    expect(poll).toHaveBeenCalledTimes(1);
});

it('stops polling once the fake clock passes the deadline', () => {
    vi.useFakeTimers();
    const poll = vi.fn();
    vi.advanceTimersByTime(60_000);
    // @righteous AbsenceAfterFixedWait
    expect(poll).not.toHaveBeenCalled();
});
