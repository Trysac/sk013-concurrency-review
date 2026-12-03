using System.Threading.Tasks;

public class R13Neg
{
    public async Task TriggerAsync()
    {
        await Task.Run(() => DoWork());
    }

    private void DoWork() {}
}
