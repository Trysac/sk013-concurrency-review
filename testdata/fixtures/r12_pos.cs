using System.Threading.Tasks;

public class R12Pos
{
    public int Compute(Task<int> task)
    {
        return task.Result;
    }
}
