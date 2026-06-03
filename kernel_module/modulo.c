#include <linux/module.h>
#include <linux/kernel.h>
#include <linux/string.h>
#include <linux/init.h>
#include <linux/proc_fs.h>
#include <linux/seq_file.h>
#include <linux/mm.h>
#include <linux/sched.h>
#include <linux/timer.h>
#include <linux/jiffies.h>
#include <linux/uaccess.h>
#include <linux/tty.h>
#include <linux/sched/signal.h>
#include <linux/fs.h>
#include <linux/slab.h>
#include <linux/sched/mm.h>
#include <linux/binfmts.h>
#include <linux/timekeeping.h>

MODULE_LICENSE("GPL");
MODULE_AUTHOR("Marcelo Juarez");
MODULE_DESCRIPTION("Modulo para leer informacion de procesos y memoria en JSON");
MODULE_VERSION("1.0");

// NOMBRE ENUNCIADO CARNET
#define PROC_NAME "continfo_pr1_so1_202010367"
#define MAX_CMDLINE_LENGTH 256

// Función para obtener la línea de comandos de un proceso
static char *get_process_cmdline(struct task_struct *task)
{
    struct mm_struct *mm;
    char *cmdline;
    unsigned long arg_start = 0, arg_end = 0;
    int len = 0, i;

    cmdline = kmalloc(MAX_CMDLINE_LENGTH, GFP_KERNEL);
    if (!cmdline)
        return NULL;

    mm = get_task_mm(task);
    if (!mm) {
        kfree(cmdline);
        return NULL;
    }

    down_read(&mm->mmap_lock);
    arg_start = mm->arg_start;
    arg_end = mm->arg_end;
    up_read(&mm->mmap_lock);

    if (arg_end > arg_start)
        len = arg_end - arg_start;
    else
        len = 0;

    if (len > MAX_CMDLINE_LENGTH - 1)
        len = MAX_CMDLINE_LENGTH - 1;

    if (len > 0) {
        if (access_process_vm(task, arg_start, cmdline, len, 0) != len) {
            mmput(mm);
            kfree(cmdline);
            return NULL;
        }
    } else {
        cmdline[0] = '\0';
    }

    cmdline[len] = '\0';

    for (i = 0; i < len; i++)
        if (cmdline[i] == '\0')
            cmdline[i] = ' ';

    while (len > 0 && cmdline[len - 1] == ' ')
        cmdline[--len] = '\0';

    mmput(mm);
    return cmdline;
}

// Función para mostrar la información en formato JSON
static int sysinfo_show(struct seq_file *m, void *v) {
    struct sysinfo si;
    struct task_struct *task;
    unsigned long total_jiffies;
    int first_process = 1;
    int process_count = 0;

    // Obtenemos la información de memoria global
    si_meminfo(&si);
    total_jiffies = jiffies;

    seq_printf(m, "{\n");
    seq_printf(m, "  \"Totalram\": %lu,\n", si.totalram << (PAGE_SHIFT - 10));
    seq_printf(m, "  \"Freeram\": %lu,\n", si.freeram << (PAGE_SHIFT - 10));

    // Contar todos los procesos para el JSON
    for_each_process(task) {
        process_count++;
    }

    seq_printf(m, "  \"Procs\": %d,\n", process_count);
    seq_printf(m, "  \"Processes\": [\n");

    // Iterar sobre todos los procesos del sistema (aqui se capturan los de Docker también)
    for_each_process(task) {
        unsigned long vsz = 0;
        unsigned long rss = 0;
        unsigned long totalram = si.totalram << (PAGE_SHIFT - 10);
        unsigned long mem_usage = 0;
        unsigned long cpu_usage = 0;
        unsigned long total_time = 0;
        char *cmdline = NULL;

        // Obtenemos VSZ y RSS
        if (task->mm) {
            vsz = task->mm->total_vm << (PAGE_SHIFT - 10);
            rss = get_mm_rss(task->mm) << (PAGE_SHIFT - 10);

            if (totalram > 0)
                mem_usage = (rss * 1000) / totalram;
        }

        // Calcular uso de CPU
        total_time = task->utime + task->stime;
        if (total_jiffies > 0) {
            cpu_usage = (total_time * 10000) / total_jiffies;
            cpu_usage = cpu_usage / num_online_cpus();
        }

        cmdline = get_process_cmdline(task);

        if (!first_process) {
            seq_printf(m, ",\n");
        } else {
            first_process = 0;
        }

        seq_printf(m, "    {\n");
        seq_printf(m, "      \"PID\": %d,\n", task->pid);
        seq_printf(m, "      \"Name\": \"%s\",\n", task->comm);
        seq_printf(m, "      \"Cmdline\": \"%s\",\n", cmdline ? cmdline : "N/A");
        seq_printf(m, "      \"vsz\": %lu,\n", vsz);
        seq_printf(m, "      \"rss\": %lu,\n", rss);
        seq_printf(m, "      \"Memory_Usage\": %lu.%lu,\n", mem_usage / 10, mem_usage % 10);
        seq_printf(m, "      \"CPU_Usage\": %lu.%02lu\n", cpu_usage / 100, cpu_usage % 100);
        seq_printf(m, "    }");

        if (cmdline)
            kfree(cmdline);
    }

    seq_printf(m, "\n  ]\n}\n");
    return 0;
}

static int sysinfo_open(struct inode *inode, struct file *file) {
    return single_open(file, sysinfo_show, NULL);
}

static const struct proc_ops sysinfo_ops = {
    .proc_open    = sysinfo_open,
    .proc_read    = seq_read,
    .proc_lseek   = seq_lseek,
    .proc_release = single_release,
};

static int __init sysinfo_init(void) {
    proc_create(PROC_NAME, 0, NULL, &sysinfo_ops);
    printk(KERN_INFO "Modulo Telemetria: cargado exitosamente\n");
    return 0;
}

static void __exit sysinfo_exit(void) {
    remove_proc_entry(PROC_NAME, NULL);
    printk(KERN_INFO "Modulo Telemetria: descargado\n");
}

module_init(sysinfo_init);
module_exit(sysinfo_exit);
