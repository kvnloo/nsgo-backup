package android.icu.text;

public final class BidiRun {
    private final int start, limit;
    private final byte level;

    BidiRun(int start, int limit, byte level) {
        this.start = start;
        this.limit = limit;
        this.level = level;
    }

    public int getStart() { return start; }
    public int getLimit() { return limit; }
    public boolean isOddRun() { return (level & 1) != 0; }
}
