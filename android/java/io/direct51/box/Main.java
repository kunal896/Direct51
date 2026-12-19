package io.direct51.box;
import android.app.*;
import android.content.*;
import android.graphics.*;
import android.os.*;
import android.view.*;
import android.widget.*;
import java.net.*;
import java.security.SecureRandom;
import java.util.*;
public final class Main extends Activity {
    private TextView state,key,addr;
    private Button buffer;
    private final Handler handler=new Handler(Looper.getMainLooper());
    private final Runnable refresh=new Runnable(){public void run(){
        state.setText(Playback.report());handler.postDelayed(this,750);
    }};
    static String secret(Context c){
        SharedPreferences p=c.getSharedPreferences("receiver",0);
        String code=p.getString("secret",null);
        if(code==null){byte[] b=new byte[16];new SecureRandom().nextBytes(b);
            StringBuilder sb=new StringBuilder();
            for(byte x:b)sb.append(String.format(Locale.US,"%02X",x&255));
            code=sb.toString();p.edit().putString("secret",code).apply();}
        return code;
    }
    private int delay=2;
    private int px(int n){return Math.round(n*getResources().getDisplayMetrics().density);}
    private LinearLayout panel;
    private TextView line(String s,int size,int color){
        TextView t=new TextView(this);t.setText(s);t.setTextSize(size);t.setTextColor(color);
        t.setPadding(0,px(3),0,px(3));panel.addView(t);return t;
    }
    private Button button(LinearLayout parent,String label,View.OnClickListener click){
        Button b=new Button(this);b.setAllCaps(false);b.setText(label);b.setTextSize(15);b.setOnClickListener(click);
        b.setOnFocusChangeListener((v,active)->{b.setBackgroundColor(active?0xff9ce6d4:0xff233449);b.setTextColor(active?0xff0b1622:Color.WHITE);});
        b.setBackgroundColor(0xff233449);b.setTextColor(Color.WHITE);
        LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,px(48),1);lp.setMargins(0,px(6),px(8),px(6));parent.addView(b,lp);return b;
    }
    private void start(boolean iec){
        Intent i=new Intent(this,Playback.class).putExtra("iec",iec).putExtra("delay",delay);
        startForegroundService(i);key.setText("Pairing key hidden");}
    @Override protected void onCreate(Bundle b){
        super.onCreate(b);
        delay=Math.max(1,Math.min(3,getSharedPreferences("receiver",0).getInt("buffer",2)));
        ScrollView root=new ScrollView(this);root.setBackgroundColor(0xff0b1622);
        panel=new LinearLayout(this);panel.setOrientation(LinearLayout.VERTICAL);panel.setPadding(px(36),px(23),px(36),px(25));root.addView(panel);
        line("Direct 5.1  v1.1",28,0xff9ce6d4).setTypeface(Typeface.DEFAULT_BOLD);
        addr=line("Looking up LAN address...",18,Color.WHITE);
        key=line("Choose Show key when pairing your PC.",16,0xffbdd0df);key.setTypeface(Typeface.MONOSPACE);
        LinearLayout row=new LinearLayout(this);panel.addView(row);
        Button first=button(row,"Start RAW",v->start(false));
        button(row,"Start IEC",v->start(true));button(row,"Stop",v->stopService(new Intent(this,Playback.class)));
        LinearLayout settings=new LinearLayout(this);panel.addView(settings);
        button(settings,"Show / hide key",v->{if(key.getText().toString().startsWith("Key "))key.setText("Pairing key hidden");
            else key.setText("Key "+secret(this).replaceAll("(.{4})(?!$)","$1 "));});
        buffer=button(settings,"Buffer: "+delay+" frame"+(delay==1?"":"s"),v->{delay=delay%3+1;getSharedPreferences("receiver",0).edit().putInt("buffer",delay).apply();buffer.setText("Buffer: "+delay+" frame"+(delay==1?"":"s"));});
        state=line("",16,0xff9ce6d4);
        line("Start RAW once. The receiver stays ready when the PC disconnects. Stop here before using Moonlight or when finished.",14,0xffa8b9cb);
        setContentView(root);first.requestFocus();
    }
    @Override protected void onResume(){super.onResume();handler.post(refresh);
        new Thread(()->{String ips="";try{for(NetworkInterface n:Collections.list(NetworkInterface.getNetworkInterfaces()))
            for(InetAddress a:Collections.list(n.getInetAddresses()))if(a instanceof Inet4Address&&a.isSiteLocalAddress())ips+=a.getHostAddress()+"  ";}catch(Exception ignored){}
            final String result=ips.isEmpty()?"Check Wi-Fi or Ethernet":ips+"  /  UDP 45151";
            runOnUiThread(()->addr.setText(result));}).start();}
    @Override protected void onPause(){handler.removeCallbacks(refresh);key.setText("Pairing key hidden");super.onPause();}
}
