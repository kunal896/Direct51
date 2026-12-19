package io.direct51.box;
import java.io.*;
import java.net.*;
import java.nio.*;
import java.security.*;
import java.util.*;
import javax.crypto.*;
import javax.crypto.spec.*;

/** One receiver per Start. A fresh receiver challenge invalidates packets from earlier runs. */
public final class Wire implements Closeable {
    public static final int PORT=45151;
    private final byte[] pair,epoch=new byte[16];
    private final DatagramSocket socket;
    private final Set<String> used=new HashSet<>();
    private final TreeMap<Integer,Slot> queue=new TreeMap<>();
    private static final class Slot {
        final byte[] frame=new byte[2560];
        int mask;
    }
    private byte[] salt,key;
    private SocketAddress peer;
    private int cursor=-1;
    private long session;
    private boolean priming=true;
    private final int prefill;
    public volatile int lost, bad, duplicate, writes;
    public volatile boolean closed;
    public volatile long last=System.nanoTime();
    public volatile String client="Waiting for the PC";
    public Wire(byte[] secret,int frames,int port)throws IOException {
        pair=secret.clone();new SecureRandom().nextBytes(epoch);
        prefill=Math.max(1,Math.min(3,frames));
        socket=new DatagramSocket(port);socket.setSoTimeout(250);
    }
    static byte[] mac(byte[] k,byte[]... parts)throws GeneralSecurityException{
        Mac m=Mac.getInstance("HmacSHA256");m.init(new SecretKeySpec(k,"HmacSHA256"));
        for(byte[] b:parts)m.update(b);return m.doFinal();
    }
    static byte[] derive(byte[] pair,byte[] epoch,byte[] salt)throws GeneralSecurityException{
        return mac(pair,new byte[]{108,105,110,107},epoch,salt);
    }
    private long lastHello;
    public void receive()throws IOException,GeneralSecurityException{
        byte[] buf=new byte[1500]; DatagramPacket p=new DatagramPacket(buf,buf.length);
        while(!closed){
            p.setLength(buf.length);
            try{socket.receive(p);}catch(SocketTimeoutException timeout){continue;}
            InetAddress from=p.getAddress();
            if(!(from.isSiteLocalAddress()||from.isLoopbackAddress()))continue;
            int n=p.getLength();
            if(n==20 && ByteBuffer.wrap(buf).getInt()==0x4435313f){
                long now=System.nanoTime();if(now-lastHello<50000000L)continue;lastHello=now;
                byte[] head=ByteBuffer.allocate(20).putInt(0x44353121).put(epoch).array();
                byte[] reply=ByteBuffer.allocate(52).put(head).put(mac(pair,head,Arrays.copyOfRange(buf,4,20))).array();
                socket.send(new DatagramPacket(reply,52,p.getSocketAddress()));continue;
            }
            if(n!=1316){bad++;continue;}
            try{accept(buf,p.getSocketAddress());}catch(GeneralSecurityException|IllegalArgumentException invalid){bad++;}
        }
    }
    private void accept(byte[] b,SocketAddress addr)throws GeneralSecurityException{
        byte[] id=Arrays.copyOf(b,16);
        boolean fresh=!Arrays.equals(id,salt);
        String token=Arrays.toString(id);
        if(fresh&&used.contains(token))return;
        if(!fresh&&!addr.equals(peer))return;
        byte[] k=fresh?derive(pair,epoch,id):key;
        int counter=ByteBuffer.wrap(b).getInt(16);if(counter<0)return;
        Cipher c=Cipher.getInstance("AES/GCM/NoPadding");
        byte[] nonce=ByteBuffer.allocate(12).putInt(8,counter).array();
        c.init(Cipher.DECRYPT_MODE,new SecretKeySpec(k,"AES"),new GCMParameterSpec(128,nonce));
        c.updateAAD(b,0,20);byte[] plain=c.doFinal(b,20,1296);
        int seq=counter>>>1, part=counter&1;
        synchronized(this){
            if(fresh){
                // Rotate the challenge after 256 accepted sessions instead of
                // permanently rejecting reconnects on a long-running receiver.
                if(used.size()>=256){
                    new SecureRandom().nextBytes(epoch);used.clear();queue.clear();
                    salt=null;key=null;peer=null;cursor=-1;priming=true;session++;
                    client="Waiting for new session";notifyAll();return;
                }
                session++;
                queue.clear();cursor=seq;priming=true;used.add(token);salt=id;key=k;peer=addr;
                client=addr.toString();lost=0;writes=0;
            }
            if(seq<cursor){duplicate++;return;}
            if(seq-cursor>5){
                lost+=seq-cursor-1;cursor=seq-1;queue.headMap(cursor).clear();priming=true;
            }
            Slot s=queue.get(seq);if(s==null){s=new Slot();queue.put(seq,s);}
            if((s.mask&(1<<part))!=0){duplicate++;return;}
            System.arraycopy(plain,0,s.frame,part*1280,1280);s.mask|=1<<part;
            last=System.nanoTime();notifyAll();
        }
    }
    public static final class Audio {
        public final int seq;public final byte[] bytes;public final long session;private final byte[] key;
        Audio(int seq,byte[] bytes,byte[] key,long session){this.seq=seq;this.bytes=bytes;this.key=key;this.session=session;}
    }
    public synchronized int depth(){return queue.size();}
    public long idle(){return (System.nanoTime()-last)/1000000L;}
    public synchronized Audio next()throws InterruptedException{
        while(!closed){
            if(queue.isEmpty()){wait(idle()>2500?1000:60);if(queue.isEmpty()){priming=true;return null;}continue;}
            int spread=queue.lastKey()-cursor;
            if(priming&&spread<prefill-1&&idle()<45){wait(5);continue;}
            Slot s=queue.get(cursor);
            if(s==null||s.mask!=3){
                if(spread<2&&idle()<40){wait(4);continue;}
                queue.remove(cursor++);lost++;continue;
            }
            queue.remove(cursor);int index=cursor++;priming=false;
            if(s.frame[0]!=11||s.frame[1]!=119||s.frame[4]!=36||(s.frame[6]&225)!=225){bad++;continue;}
            return new Audio(index,s.frame,key,session);
        }return null;
    }
    public synchronized void written(Audio a)throws IOException,GeneralSecurityException{
        if(a.key!=key||closed)return;
        if(++writes%16!=1)return;
        byte[] h=ByteBuffer.allocate(12).putInt(0x4435312b).putInt(a.seq+1).putInt(lost).array();
        byte[] reply=ByteBuffer.allocate(44).put(h).put(mac(key,h)).array();
        socket.send(new DatagramPacket(reply,44,peer));
    }
    public synchronized void close(){closed=true;socket.close();notifyAll();}
    public static short[] iec(byte[] b){
        short[] burst=new short[3072];burst[0]=(short)0xf872;burst[1]=0x4e1f;
        burst[2]=(short)(1|((b[5]&7)<<8));burst[3]=(short)(b.length*8);
        ByteBuffer.wrap(b).asShortBuffer().get(burst,4,b.length/2);return burst;
    }
}
