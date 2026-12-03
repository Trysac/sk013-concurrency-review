package fixtures;

public class R08Pos {
    private final Object x = new Object();

    public void fetch(HttpClientWrapper http) {
        synchronized(x){ http.send(); }
    }
}
