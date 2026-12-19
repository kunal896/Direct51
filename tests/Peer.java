package io.direct51.box;
import java.nio.file.*;
import java.io.*;
import java.util.*;
public class Peer{
 public static void main(String[] args)throws Exception{
  byte[] sample=Files.readAllBytes(Paths.get("channels.ac3"));
  ByteArrayOutputStream recv=new ByteArrayOutputStream(),iec=new ByteArrayOutputStream();
  try(Wire w=new Wire(new byte[16],2,45151)){
   Thread t=new Thread(()->{try{w.receive();}catch(Exception e){if(!w.closed)throw new RuntimeException(e);}});
   t.setDaemon(true);t.start();
   System.out.println("READY");
   long start=System.nanoTime();int n=0;
   while(n<sample.length/1792){
    if((System.nanoTime()-start)>80000000000L)throw new IOException("timeout at "+n);
    Wire.Audio frame=w.next();if(frame==null)continue;
    if(!Arrays.equals(frame.bytes,Arrays.copyOfRange(sample,n*1792,(n+1)*1792)))throw new IOException("corrupt or missing frame "+n+" seq "+frame.seq);
    recv.write(frame.bytes);
    for(short x:Wire.iec(frame.bytes)){iec.write(x);iec.write(x>>>8);}
    w.written(frame);n++;
   }
   if(w.lost!=1||w.bad<1||w.duplicate<1)throw new AssertionError("gap, tamper, duplicate counters");
   System.out.printf("Frames %d, intentional losses %d, rejected %d, duplicate or stale %d%n",n,w.lost,w.bad,w.duplicate);
   Files.write(Paths.get("received.ac3"),recv.toByteArray());Files.write(Paths.get("received.iec"),iec.toByteArray());
  }
 }
}
