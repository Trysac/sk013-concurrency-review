using System;
using System.Threading.Tasks;

public class R11Neg
{
    public async Task LoadAsync()
    {
        await Task.Delay(10);
    }

    public async void OnButtonClick(object sender, EventArgs e)
    {
        await Task.Delay(10);
    }
}
