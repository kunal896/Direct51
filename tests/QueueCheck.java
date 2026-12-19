package io.direct51.box;

import java.net.*;
import java.nio.ByteBuffer;
import java.nio.file.*;
import java.util.Arrays;
import javax.crypto.Cipher;
import javax.crypto.spec.*;

// Local synthetic sessions. The production receiver runs unchanged.
public class QueueCheck {
    static final byte[] pair=new byte[16];
    static byte[] sample;
    static DatagramSocket pc;
    static final int PORT=45152;
    static void send(byte[] p)throws Exception {
        pc.send(new DatagramPacket(p,p.length,InetAddress.getByName("127.0.0.1"),PORT));
    }
    static class Session {
        byte[] id=new byte[16], key,challenge;
        Session(int index)throws Exception {
            ByteBuffer.wrap(id).putInt(index);
            Thread.sleep(60);
            send(ByteBuffer.allocate(20).putInt(0x4435313f).put(id).array());
            byte[] b=new byte[52];pc.receive(new DatagramPacket(b,b.length));
            challenge=Arrays.copyOfRange(b,4,20);
            key=Wire.derive(pair,challenge,id);
        }
        void frame(int seq)throws Exception {
            for(int i=0;i<2;i++){
                int part=2*seq+i;
                byte[] h=ByteBuffer.allocate(20).put(id).putInt(part).array();
                Cipher c=Cipher.getInstance("AES/GCM/NoPadding");
                c.init(Cipher.ENCRYPT_MODE,new SecretKeySpec(key,"AES"),
                    new GCMParameterSpec(128,ByteBuffer.allocate(12).putInt(8,part).array()));
                c.updateAAD(h);
                send(ByteBuffer.allocate(1316).put(h).put(c.doFinal(sample,i*1280,1280)).array());
            }
        }
    }
    static Wire.Audio receiveSession(Wire w,Session sender,long previous)throws Exception{
        // Pace and wait for a complete authenticated frame. A scheduler pause
        // can legitimately expire an incomplete frame, so use subsequent
        // sequence numbers rather than reusing an expired nonce.
        for(int seq=0;seq<8;seq++){
            sender.frame(seq);
            Wire.Audio a=w.next();
            if(a!=null && a.session>previous)return a;
        }
        throw new AssertionError("session did not resume, lost="+w.lost+" bad="+w.bad+" duplicate="+w.duplicate+" closed="+w.closed+" depth="+w.depth());
    }
    public static void main(String[] args)throws Exception{
        sample=Files.readAllBytes(Paths.get("channels.ac3"));
        try (Wire w=new Wire(pair,1,PORT);DatagramSocket client=new DatagramSocket()){
            pc=client;pc.setSoTimeout(2000);
            Thread t=new Thread(()->{try{w.receive();}catch(Exception e){if(!w.closed)throw new RuntimeException(e);}});
            t.setDaemon(true);t.start();
            Session a=new Session(1);
            send(new byte[12]);
            for(int j=0;j<=32;j++){a.frame(j);Thread.sleep(4);}
            Thread.sleep(120);
            if(w.depth()>6||w.lost<20||w.bad<1)throw new AssertionError("queue bound or malformed datagram");
            Session b=new Session(2);
            b.frame(0);Thread.sleep(50);
            a.frame(40);b.frame(1);Thread.sleep(100);
            if(w.next().seq!=0||w.next().seq!=1||w.depth()!=0)throw new AssertionError("retired session or restart");
            b.frame(0);Thread.sleep(100);
            if(w.duplicate==0||w.depth()!=0)throw new AssertionError("stale frame accepted");
            System.out.println("PASS bounded queue, malformed packet, sender restart, retired session and stale frames");
            // Simulate the receiver's idle clock advancing beyond the old
            // two-minute limit. The listening socket must accept a new sender.
            w.last=System.nanoTime()-130000000000L;
            if(w.next()!=null || w.idle()<120000 || w.closed)throw new AssertionError("idle receiver");
            Session fresh=new Session(3);
            fresh.frame(0);
            Wire.Audio resumed=w.next();
            if(resumed==null)resumed=w.next();
            if(resumed==null||resumed.seq!=0||w.idle()>1000)throw new AssertionError("resume after idle");
            System.out.println("PASS fresh authenticated sender after simulated 130 seconds idle");
            // The receiver can stay up across hundreds of successful sessions.
            long previous=resumed.session;
            for(int i=4;i<=256;i++){
                Session next=new Session(i);
                Wire.Audio frame=receiveSession(w,next,previous);
                if(frame.session!=previous+1)throw new AssertionError("session count "+i);
                previous=frame.session;
            }
            Session rotate=new Session(257);rotate.frame(0);
            Thread.sleep(100);
            if(w.depth()!=0)throw new AssertionError("expected challenge rotation");
            Session afterRotate=new Session(258);
            if(Arrays.equals(rotate.challenge,afterRotate.challenge))throw new AssertionError("challenge not rotated");
            Wire.Audio frame=receiveSession(w,afterRotate,previous);
            if(frame.session!=previous+2)throw new AssertionError("resume after epoch rotation");
            System.out.println("PASS 256 session limit rotates challenge and accepts next sender");
        }
    }
}
