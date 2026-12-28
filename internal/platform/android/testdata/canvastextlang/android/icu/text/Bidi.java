package android.icu.text;

public final class Bidi {
    public static final byte LEVEL_DEFAULT_LTR = 0x7e;

    private BidiRun[] runs = new BidiRun[0];

    public void setPara(String text, byte level, byte[] embeddings) {
        java.text.Bidi bidi = new java.text.Bidi(text, java.text.Bidi.DIRECTION_DEFAULT_LEFT_TO_RIGHT);
        int n = bidi.getRunCount();
        byte[] levels = new byte[n];
        runs = new BidiRun[n];
        for (int i = 0; i < n; i++) {
            levels[i] = (byte) bidi.getRunLevel(i);
            runs[i] = new BidiRun(bidi.getRunStart(i), bidi.getRunLimit(i), levels[i]);
        }
        java.text.Bidi.reorderVisually(levels, 0, runs, 0, n);
    }

    public int countRuns() { return runs.length; }
    public BidiRun getVisualRun(int i) { return runs[i]; }
}
