package com.chuxiangjian;

import android.app.Service;
import android.content.Intent;
import android.os.IBinder;
import android.util.Log;
import java.io.*;

public class GoService extends Service {
    private static final String TAG = "Chuxiangjian";
    private Process goProcess;

    @Override
    public void onCreate() {
        super.onCreate();
        startGoBackend();
    }

    private void startGoBackend() {
        new Thread(() -> {
            try {
                String binaryName = "chuxiangjian_android";
                File binaryFile = new File(getFilesDir(), binaryName);

                if (!binaryFile.exists()) {
                    InputStream is = getAssets().open(binaryName);
                    OutputStream os = new FileOutputStream(binaryFile);
                    byte[] buf = new byte[8192];
                    int len;
                    while ((len = is.read(buf)) != -1) os.write(buf, 0, len);
                    os.close();
                    is.close();
                    binaryFile.setExecutable(true);
                }

                ProcessBuilder pb = new ProcessBuilder(binaryFile.getAbsolutePath());
                pb.environment().put("DB_PATH", getFilesDir().getAbsolutePath() + "/chat.db");
                pb.environment().put("PORT", "8080");
                pb.directory(getFilesDir());
                pb.redirectErrorStream(true);

                goProcess = pb.start();
                BufferedReader r = new BufferedReader(new InputStreamReader(goProcess.getInputStream()));
                String line;
                while ((line = r.readLine()) != null) Log.i(TAG, line);
                goProcess.waitFor();
            } catch (Exception e) {
                Log.e(TAG, "Go backend error", e);
            }
        }).start();
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        return START_STICKY;
    }

    @Override
    public void onDestroy() {
        super.onDestroy();
        if (goProcess != null) goProcess.destroy();
    }

    @Override
    public IBinder onBind(Intent intent) { return null; }
}
