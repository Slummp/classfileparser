module testcases.module {
    requires java.logging;

    exports testcases;

    opens testcases to java.base;

    uses java.lang.Runnable;

    provides java.lang.Runnable with testcases.Service;
}
