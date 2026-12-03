package fixtures;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class R09Pos {
    public void runPool() {
        ExecutorService pool = Executors.newFixedThreadPool(4);
        pool.submit(() -> {});
    }
}
