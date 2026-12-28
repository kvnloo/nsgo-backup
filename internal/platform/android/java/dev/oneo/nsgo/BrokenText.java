package dev.oneo.nsgo;

import android.graphics.Paint;
import android.text.GetChars;
import android.text.Layout;
import android.text.PrecomputedText;
import android.text.SpannableString;
import android.text.Spanned;
import android.text.StaticLayout;
import android.text.TextDirectionHeuristic;
import android.text.TextPaint;
import android.text.TextUtils;
import android.text.style.MetricAffectingSpan;
import android.text.style.ReplacementSpan;
import java.util.Arrays;
import java.util.List;
import java.util.function.Function;

/**
 * A text StaticLayout breaks into given lines, as it takes none and has no setting for spaces alone or for any character. While the layout is built it reads a working copy of the text, as long as it is, whose widths and characters leave it no other place to break: each line's first character is as wide as the line and the rest next to nothing, and zero width spaces stand for its last and for the last white space it hangs, which a line may always break after, and which take the direction of their neighbors. From then on it reads the text itself, so what is drawn, copied, selected and spoken is that alone, at its own widths.
 */
final class BrokenText implements Spanned, GetChars {
    private static final char ZERO_WIDTH_SPACE = '\u200b', OBJECT = '\ufffc';

    private Spanned text;

    private BrokenText(Spanned text) {
        this.text = text;
    }

    /** Makes the rest of a line too narrow to break it. */
    private static class Width extends MetricAffectingSpan {
        /** Android 9 draws at no scale below this, and at a much smaller one as at 1. */
        private static final float NARROW = 1f / 64;

        @Override
        public void updateMeasureState(TextPaint paint) {
            // Fractions of a pixel count.
            paint.setFlags(paint.getFlags() | Paint.SUBPIXEL_TEXT_FLAG | Paint.LINEAR_TEXT_FLAG);
            paint.setLetterSpacing(0);
            paint.setTextScaleX(NARROW);
        }

        @Override
        public void updateDrawState(TextPaint paint) {
            updateMeasureState(paint);
        }
    }

    /** Makes the characters it is set on as wide as a line. */
    private static final class LineWidth extends Width {
        private final String chars;
        private final float width;

        LineWidth(String chars, float width) {
            this.chars = chars;
            this.width = width;
        }

        @Override
        public void updateMeasureState(TextPaint paint) {
            super.updateMeasureState(paint);
            paint.setTextScaleX(1);
            float own = paint.getRunAdvance(chars, 0, chars.length(), 0, chars.length(), false, chars.length()); // measureText rounds up
            if (own > 0) paint.setTextScaleX(width / own);
        }
    }

    /** How wide each character of text is on one line, at the first of a cluster, as StaticLayout measures it to break lines. */
    static float[] advances(CharSequence text, TextPaint paint, TextDirectionHeuristic direction) {
        PrecomputedText measured = PrecomputedText.create(text, new PrecomputedText.Params.Builder(paint)
                .setTextDirection(direction)
                .setBreakStrategy(Layout.BREAK_STRATEGY_SIMPLE)
                .setHyphenationFrequency(Layout.HYPHENATION_FREQUENCY_NONE)
                .build());
        float[] out = new float[text.length()];
        for (int i = 0; i < out.length; i++) out[i] = measured.getWidth(i, i + 1);
        LineWrap.spread(text.toString(), out);
        return out;
    }

    /** How much less a line is wide than its characters' advances: Android 15 trims letter spacing from its ends. */
    static float trimmed(CharSequence text, float[] advances, TextPaint paint) {
        float most = 0;
        for (int start = 0; start < text.length(); ) {
            int end = TextUtils.indexOf(text, '\n', start);
            if (end < 0) end = text.length();
            // Where a tab ends is up to the line, not its advance.
            int stop = TextUtils.indexOf(text, '\t', start, end);
            if (stop < 0) stop = end;
            float sum = 0;
            for (int i = start; i < stop; i++) sum += advances[i];
            most = Math.max(most, sum - Layout.getDesiredWidth(text, start, stop, paint));
            start = end + 1;
        }
        return most;
    }

    /** Builds a layout, width pixels wide, of the text builderOf is given, breaking the first forced of lines where they end. indent is a paragraph's first line's. */
    static StaticLayout layout(Spanned text, List<LineWrap.Line> lines, int forced, int width, int indent, TextPaint paint,
            Function<CharSequence, StaticLayout.Builder> builderOf) {
        char[] chars = new char[text.length()];
        TextUtils.getChars(text, 0, chars.length, chars, 0);
        String shown = new String(chars);
        boolean[] ends = LineWrap.clusterEnds(shown);
        int[] first = new int[forced]; // the end of the cluster that takes the line's width, or its start for none
        for (int i = 0; i < forced; i++) {
            LineWrap.Line line = lines.get(i);
            first[i] = line.start;
            if (!line.soft) continue;
            // Android 9 breaks before no closing punctuation after a space.
            for (int at = line.content; at < line.end; at++) chars[at] = at == line.end - 1 ? ZERO_WIDTH_SPACE : ' ';
            int last = line.content > line.start ? Character.offsetByCodePoints(shown, line.content, -1) : line.start;
            if (last < line.content && !replaced(text, last)) {
                int end = nextEnd(ends, line.start);
                boolean tab = shown.substring(line.start, line.content).indexOf('\t') >= 0;
                // A line with a tab keeps its own widths, which end where they should: stops are where they are.
                if (!tab && !replaced(text, line.start)) first[i] = Math.min(end, line.content);
                if (end < line.content) Arrays.fill(chars, last, line.content, ZERO_WIDTH_SPACE);
            } else if (line.end < shown.length() && !Character.isLetterOrDigit(shown.codePointAt(line.end))
                    && !Character.isSurrogate(chars[line.end])) {
                // An attachment ends it: a line may break between that and another, not between it and a full stop.
                chars[line.end] = OBJECT;
            }
        }
        String working = new String(chars);
        SpannableString copy = new SpannableString(working);
        TextUtils.copySpansFrom(text, 0, text.length(), Object.class, copy, 0);
        for (int i = 0; i < forced; i++) {
            LineWrap.Line line = lines.get(i);
            int end = first[i];
            if (end == line.start) continue;
            float room = width - (i == 0 || !lines.get(i - 1).soft ? indent : 0) - 0.5f;
            Width rest = new Width();
            if (end < line.end) copy.setSpan(rest, end, line.end, SPAN_EXCLUSIVE_EXCLUSIVE);
            if (end < line.content) room -= Layout.getDesiredWidth(copy, end, line.content, paint);
            if (room < 1) {
                copy.removeSpan(rest);
                continue;
            }
            copy.setSpan(new LineWidth(working.substring(line.start, end), room), line.start, end,
                    SPAN_EXCLUSIVE_EXCLUSIVE);
        }
        BrokenText broken = new BrokenText(copy);
        StaticLayout layout = builderOf.apply(broken).build();
        broken.text = text;
        return layout;
    }

    private static int nextEnd(boolean[] ends, int at) {
        do at++; while (!ends[at]);
        return at;
    }

    private static boolean replaced(Spanned text, int at) {
        return text.getSpans(at, at + 1, ReplacementSpan.class).length > 0;
    }

    @Override
    public int length() {
        return text.length();
    }

    @Override
    public char charAt(int i) {
        return text.charAt(i);
    }

    @Override
    public CharSequence subSequence(int start, int end) {
        return text.subSequence(start, end);
    }

    @Override
    public String toString() {
        return text.toString();
    }

    @Override
    public void getChars(int start, int end, char[] dest, int at) {
        TextUtils.getChars(text, start, end, dest, at);
    }

    @Override
    public <T> T[] getSpans(int start, int end, Class<T> type) {
        return text.getSpans(start, end, type);
    }

    @Override
    public int getSpanStart(Object span) {
        return text.getSpanStart(span);
    }

    @Override
    public int getSpanEnd(Object span) {
        return text.getSpanEnd(span);
    }

    @Override
    public int getSpanFlags(Object span) {
        return text.getSpanFlags(span);
    }

    @Override
    public int nextSpanTransition(int start, int limit, Class type) {
        return text.nextSpanTransition(start, limit, type);
    }
}
