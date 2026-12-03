package fixtures;

public class R10Pos {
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
        synchronized(lockB) {
            synchronized(lockA) {
                doWork();
            }
        }
    }

    private void doWork() {}
}
