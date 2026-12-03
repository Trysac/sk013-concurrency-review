package fixtures;

import java.util.concurrent.locks.ReentrantLock;

public class R08Neg {
    private final ReentrantLock lock = new ReentrantLock();

    public void fetch(HttpClientWrapper http) {
        lock.lock();
        try {
            http.send();
        } finally {
            lock.unlock();
        }
    }
}
