package io.direct51.box;
import android.app.*;
import android.content.*;
import android.media.*;
import android.os.*;
import android.util.Log;
import java.util.concurrent.*;
public final class Playback extends Service {
    private static volatile String status="Stopped",route="";
    private static volatile Wire current;
    private static volatile boolean useIEC;
    private static volatile int underruns;
    private AudioManager audio;private PowerManager.WakeLock lock;
    private final ExecutorService worker=Executors.newSingleThreadExecutor();
    private volatile int generation;
    private volatile boolean focusLost;
    private final AudioManager.OnAudioFocusChangeListener focus=change->{
        if(change<0)focusLost=true;
    };
    static String report(){
        Wire w=current;
        if(w==null)return status;
        return (useIEC?"IEC 61937":"RAW AC3")+"   /   5.1   /   48 kHz   /   448 kbps\n"+status+"  "+w.client+"\n"+
            "Written "+w.writes+"    Queued "+w.depth()+"    Lost "+w.lost+"    Invalid "+w.bad+"    Underruns "+underruns+"\n"+route;
    }
    @Override public void onCreate(){
        super.onCreate();audio=getSystemService(AudioManager.class);
        NotificationManager nm=getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("audio","Audio receiver",NotificationManager.IMPORTANCE_LOW));
        PendingIntent open=PendingIntent.getActivity(this,0,new Intent(this,Main.class),PendingIntent.FLAG_IMMUTABLE);
        PendingIntent stop=PendingIntent.getService(this,1,new Intent(this,Playback.class).setAction("stop"),PendingIntent.FLAG_IMMUTABLE);
        startForeground(21,new Notification.Builder(this,"audio").setSmallIcon(android.R.drawable.ic_media_play)
            .setContentTitle("Direct 5.1").setContentText("Listening on your local network").setOngoing(true)
            .setContentIntent(open).addAction(android.R.drawable.ic_media_pause,"Stop",stop).build());
        lock=getSystemService(PowerManager.class).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK,"Direct51:Playback");lock.acquire();
    }
    @Override public int onStartCommand(Intent i,int flags,int id){
        if(i==null||"stop".equals(i.getAction())){stopSelf();return START_NOT_STICKY;}
        final int g=++generation;Wire old=current;if(old!=null)old.close();
        boolean iec=i.getBooleanExtra("iec",false);int delay=i.getIntExtra("delay",2);
        String code=Main.secret(this);byte[] secret=new byte[16];for(int j=0;j<16;j++)secret[j]=(byte)Integer.parseInt(code.substring(2*j,2*j+2),16);
        worker.execute(()->{
            while(generation==g && !Thread.currentThread().isInterrupted()){
                listen(g,secret,iec,delay);
                if(generation!=g || Thread.currentThread().isInterrupted())break;
                try{Thread.sleep(1000);}catch(InterruptedException e){Thread.currentThread().interrupt();break;}
            }
        });return START_NOT_STICKY;
    }
    @Override public IBinder onBind(Intent i){return null;}
    @Override public void onDestroy(){
        generation++;Wire w=current;if(w!=null)w.close();worker.shutdownNow();
        if(lock.isHeld())lock.release();stopForeground(true);super.onDestroy();
    }
    private AudioTrack open(boolean iec){
        int fmt=iec?AudioFormat.ENCODING_IEC61937:AudioFormat.ENCODING_AC3;
        int frame=iec?6144:1792;RuntimeException last=null;
        for(int mask:iec?new int[]{12}:new int[]{252,12}){
            AudioTrack t=null;
            try{
                int min=AudioTrack.getMinBufferSize(48000,mask,fmt);
                int n=Math.max(2,(min+frame-1)/frame);
                t=new AudioTrack.Builder().setAudioAttributes(new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA)
                    .setContentType(AudioAttributes.CONTENT_TYPE_MOVIE).build()).setAudioFormat(new AudioFormat.Builder()
                    .setEncoding(fmt).setChannelMask(mask).setSampleRate(48000).build())
                    .setTransferMode(AudioTrack.MODE_STREAM).setBufferSizeInBytes(n*frame).build();
                for(AudioDeviceInfo d:audio.getDevices(AudioManager.GET_DEVICES_OUTPUTS))
                    if(d.getType()==AudioDeviceInfo.TYPE_LINE_DIGITAL){t.setPreferredDevice(d);break;}
                t.play();return t;
            }catch(RuntimeException e){last=e;if(t!=null)t.release();}
        }throw last;
    }
    private static void write(AudioTrack t,byte[] data,boolean iec,Wire wire)throws InterruptedException{
        short[] s=iec?Wire.iec(data):null;int total=iec?s.length:data.length;
        long until=SystemClock.elapsedRealtime()+600;
        for(int p=0;p<total;){
            if(wire.closed)throw new InterruptedException();
            int n=iec?t.write(s,p,total-p,AudioTrack.WRITE_NON_BLOCKING):t.write(data,p,total-p,AudioTrack.WRITE_NON_BLOCKING);
            if(n<0||SystemClock.elapsedRealtime()>until)throw new IllegalStateException("AudioTrack stalled or write error "+n);
            if(n==0)Thread.sleep(3);else p+=n;
        }
    }
    private void listen(int g,byte[] secret,boolean iec,int delay){
        Wire w=null;AudioTrack track=null;boolean hasFocus=false;
        String end="Listening again";
        long activeSession=-1,blockedSession=-1;
        try{
            if(generation!=g)return;
            w=new Wire(secret,delay,Wire.PORT);final Wire wire=w;
            useIEC=iec;status="Listening";route="";underruns=0;current=w;
            Thread net=new Thread(()->{try{wire.receive();}catch(Exception e){if(!wire.closed)Log.w("Direct51","LAN stopped",e);}finally{wire.close();}},"Direct51 UDP");
            net.start();
            while(generation==g&&!w.closed){
                Wire.Audio a=w.next();
                if(a==null){
                    if(w.idle()>2500){
                        if(track!=null){track.release();track=null;}
                        if(hasFocus){audio.abandonAudioFocus(focus);hasFocus=false;}
                        blockedSession=-1;focusLost=false;
                        status="Ready - waiting for PC";route="Sender idle; no timeout";
                    }
                    continue;
                }
                try{
                    if(activeSession!=a.session){
                        activeSession=a.session;blockedSession=-1;focusLost=false;
                        if(track!=null){track.release();track=null;}
                        if(hasFocus){audio.abandonAudioFocus(focus);hasFocus=false;}
                    }
                    if(focusLost){
                        if(track!=null){track.release();track=null;}
                        if(hasFocus){audio.abandonAudioFocus(focus);hasFocus=false;}
                        blockedSession=activeSession;focusLost=false;
                    }
                    if(blockedSession==activeSession){
                        status="Audio paused - other player has focus";
                        route="Stop PC audio and start again when ready";
                        continue;
                    }
                    if(!hasFocus){
                        hasFocus=audio.requestAudioFocus(focus,AudioManager.STREAM_MUSIC,AudioManager.AUDIOFOCUS_GAIN)==AudioManager.AUDIOFOCUS_REQUEST_GRANTED;
                        if(!hasFocus){
                            blockedSession=activeSession;
                            status="Waiting for other player";route="Stop PC audio and start again";continue;
                        }
                    }
                    if(track==null)track=open(iec);
                    write(track,a.bytes,iec,w);w.written(a);
                    if(w.writes%16==1){
                        AudioDeviceInfo d=track.getRoutedDevice();route="Output type "+(d==null?"unknown":d.getType())+"   /   UDP 45151";
                        underruns=track.getUnderrunCount();status="Playing";
                    }
                }catch(RuntimeException e){
                    if(track!=null){track.release();track=null;}
                    if(hasFocus){audio.abandonAudioFocus(focus);hasFocus=false;}
                    status="Audio unavailable";route=e.toString();Log.w("Direct51","Encoded output unavailable",e);Thread.sleep(700);
                }
            }
        }catch(InterruptedException e){if(generation!=g || Thread.currentThread().isInterrupted())Thread.currentThread().interrupt();}
        catch(Exception e){end="Retrying: "+e;Log.e("Direct51","Receiver stopped",e);}
        finally{
            if(w!=null)w.close();if(track!=null)track.release();if(hasFocus)audio.abandonAudioFocus(focus);
            if(current==w || current==null){current=null;status=generation==g?end:"Stopped";}
        }
    }
}
