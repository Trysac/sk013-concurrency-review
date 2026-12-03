package fixtures;

public class R10Neg {
    private final Object lockA = new Object();
    private final Object lockB = new Object();

    public void first() {
        synchronized(lockA) {
            synchronized(lockB) {
                doWork();
            }
        }
    }

    public void second() {
        synchronized(lockA) {
            synchronized(lockB) {
                doWork();
            }
        }
    }

    private void doWork() {}
}
