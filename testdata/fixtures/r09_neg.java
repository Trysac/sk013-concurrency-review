package fixtures;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class R09Neg {
    public void runPool() {
        try (ExecutorService pool = Executors.newVirtualThreadPerTaskExecutor()) {
            pool.submit(() -> {});
        }
    }
}
