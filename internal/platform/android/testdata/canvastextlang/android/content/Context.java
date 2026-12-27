package android.content;

import android.content.res.Resources;

public class Context {
    private final Resources resources = new Resources();

    public Resources getResources() { return resources; }
    public String getPackageName() { return "dev.oneo.nsgo.test"; }
    public <T> T getSystemService(Class<T> serviceClass) { return null; }
}
