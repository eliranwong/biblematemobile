package ai.biblemate.mobile;

import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Environment;
import android.provider.Settings;

import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;

import java.io.File;

import mobilecore.Mobilecore;

@CapacitorPlugin(name = "BibleMateCore")
public class BibleMateCorePlugin extends Plugin {
    private static String serverUrl = "";
    private static String resolvedDataDir = "";

    private String resolveBaseDir() {
        File docsBibleMate = new File(
            Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOCUMENTS),
            "biblemate"
        );
        if (docsBibleMate.exists() && docsBibleMate.isDirectory() && docsBibleMate.canRead() && docsBibleMate.canWrite()) {
            return docsBibleMate.getAbsolutePath();
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R && docsBibleMate.exists() && !Environment.isExternalStorageManager()) {
            try {
                Intent intent = new Intent(Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION);
                intent.setData(Uri.parse("package:" + getContext().getPackageName()));
                intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                getContext().startActivity(intent);
            } catch (Exception ignored) {
            }
        }
        File appDir = new File(getContext().getFilesDir(), "biblemate");
        if (!appDir.exists()) {
            //noinspection ResultOfMethodCallIgnored
            appDir.mkdirs();
        }
        return appDir.getAbsolutePath();
    }

    @PluginMethod
    public void startServer(PluginCall call) {
        try {
            if (serverUrl.isEmpty()) {
                resolvedDataDir = resolveBaseDir();
                serverUrl = Mobilecore.startServer(resolvedDataDir);
            }
            JSObject ret = new JSObject();
            ret.put("url", serverUrl);
            ret.put("dataDir", resolvedDataDir);
            call.resolve(ret);
        } catch (Exception e) {
            call.reject("Failed to start BibleMate Go core: " + e.getMessage(), e);
        }
    }

    @PluginMethod
    public void getServerUrl(PluginCall call) {
        JSObject ret = new JSObject();
        ret.put("url", serverUrl);
        call.resolve(ret);
    }

    @PluginMethod
    public void getPendingDeepLink(PluginCall call) {
        JSObject ret = new JSObject();
        call.resolve(ret);
    }

    @Override
    protected void handleOnNewIntent(Intent intent) {
        super.handleOnNewIntent(intent);
        if (intent != null && intent.getData() != null) {
            Mobilecore.acceptDeepLink(intent.getData().toString());
        }
    }
}
