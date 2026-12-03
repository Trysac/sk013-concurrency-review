using System.Threading.Tasks;

public class R12Neg
{
    public async Task<int> ComputeAsync(Task<int> task)
    {
        return await task;
    }
}
