package dev.oneo.nsgo;

import java.util.LinkedHashSet;
import java.util.function.UnaryOperator;

/**
 * The media types the documents UI filters files by. A file on the device has
 * the type Android's own table gives its extension, which is often not the
 * registered one and differs between versions: text/comma-separated-values for
 * .csv, application/javascript for .js. Plain Java, so host JVM tests run it.
 */
final class FileTypes {
    /** The type Android gives a file whose extension its table lacks. */
    static final String UNKNOWN = "application/octet-stream";

    private FileTypes() {}

    /**
     * Returns the media types in offered, where the extensions a type stands
     * for follow it (".csv"), with the types typeOf gives those extensions, and
     * UNKNOWN for a type none of whose extensions it knows.
     */
    static String[] resolve(String[] offered, UnaryOperator<String> typeOf) {
        LinkedHashSet<String> types = new LinkedHashSet<>();
        for (int i = 0; i < offered.length; ) {
            types.add(offered[i++]);
            boolean named = false, known = false;
            for (; i < offered.length && offered[i].startsWith("."); i++) {
                named = true;
                String type = typeOf.apply(offered[i].substring(1));
                if (type == null) continue;
                known = true;
                types.add(type);
            }
            if (named && !known) types.add(UNKNOWN);
        }
        return types.toArray(new String[0]);
    }
}
