package android.icu.lang;

public final class UCharacter {
    public static boolean hasBinaryProperty(int ch, int which) {
        if (which == UProperty.EMOJI || which == UProperty.EMOJI_COMPONENT) {
            return ch >= 0x1F300 || ch == 0xFE0F || ch == 0x200D;
        }
        return false;
    }
}
