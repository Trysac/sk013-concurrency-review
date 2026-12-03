using System.Threading.Tasks;

public class R13Pos
{
    public void Trigger()
    {
        Task.Run(() => DoWork());
    }

    private void DoWork() {}
}
